package app

import (
	"io"

	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

// Service is the minimal A1 dispatch layer over the registry.
// WHY fail-closed: unknown operations and missing rights are rejected
// before any handler runs; unimplemented operations answer UNAVAILABLE
// without side effects (03/09). A2-A6 add handlers behind this same gate.
type Service struct {
	Registry      *Registry
	Clock         Clock
	Generation    int64
	NewRequestID  func() string
	Catalog       CatalogPort  // optional A2 read port; nil fails catalog ops closed
	Provider      ProviderPort // optional A3 provider port; nil fails provider ops closed
	Jobs          JobStore     // optional A4 persistence; nil fails job ops closed
	Coverage      CoveragePort // planner evidence source (A4)
	Worker        *Worker      // optional A4 execution engine
	Snapshot      SnapshotPort // optional A5 snapshot reads
	Artifacts     ArtifactStore
	ExportPlans   ExportPlanStore
	ParquetWriter func(w io.Writer, bars []domain.Bar) error
}

func NewService(clock Clock) *Service {
	return &Service{
		Registry:     NewRegistry(operationCatalog()),
		Clock:        clock,
		NewRequestID: func() string { return domain.NewID("req") },
	}
}

// CapabilitiesResult is the A1 capabilities_list payload: every registered
// operation with its personalised availability. WHY per-actor filtering:
// an actor without the right must not learn handler internals beyond the
// public catalog contract; disabledReason carries the distinction (03).
type CapabilitiesResult struct {
	Items []CapabilityItem `json:"items"`
}

type CapabilityItem struct {
	OperationID    string `json:"operationId"`
	Right          string `json:"right"`
	Package        string `json:"package"`
	Implemented    bool   `json:"implemented"`
	DisabledReason string `json:"disabledReason,omitempty"`
	Status         string `json:"status"` // implemented|unavailable
}

// Dispatch executes one request through: lookup -> schema -> rights ->
// handler. The request ID is always server-generated when absent.
func (s *Service) Dispatch(req Request) (Envelope, *domain.AppError) {
	reqID := req.RequestID
	if reqID == "" {
		reqID = s.NewRequestID()
	}
	env := Envelope{
		RequestID:       reqID,
		ContractVersion: ContractVersion,
		Timestamp:       domain.FormatUTC(s.Clock.Now()),
		Generation:      s.Generation,
	}
	op, ok := s.Registry.Get(req.OperationID)
	if !ok {
		return env, withReqID(domain.InvalidInput("operationId", "unknown operation: "+req.OperationID), reqID)
	}
	if err := s.Registry.ValidateParams(op, req.Params); err != nil {
		if ae, isAE := err.(*domain.AppError); isAE {
			return env, withReqID(ae, reqID)
		}
		return env, withReqID(domain.InvalidInput("params", err.Error()), reqID)
	}
	if req.Actor.ID == "" {
		return env, withReqID(&domain.AppError{Code: domain.ErrUnauthenticated, Message: "no authenticated actor"}, reqID)
	}
	if !req.Actor.HasRight(op.Right) {
		return env, withReqID(domain.Forbidden("actor lacks right "+op.Right+" for "+op.ID), reqID)
	}
	if !op.Implemented {
		return env, withReqID(domain.Unavailable(op.ID), reqID)
	}
	switch op.ID {
	case "quality_get":
		res, aerr := s.handleQuality(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "sample_get":
		res, aerr := s.handleSample(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "export_preview":
		res, aerr := s.handleExportPreview(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "export_start":
		res, aerr := s.handleExportStart(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "fetch_plan":
		res, aerr := s.handleFetchPlan(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "fetch_start":
		res, aerr := s.handleFetchStart(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "jobs_list":
		res, aerr := s.handleJobsList(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "job_get":
		res, aerr := s.handleJobGet(req.Actor, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "job_pause", "job_resume", "job_cancel":
		res, aerr := s.handleJobControl(req.Actor, op, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "discovery_refresh", "availability_probe":
		res, aerr := s.handleProbeStart(req.Actor, op, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "capabilities_list":
		env.Result = s.capabilities(req.Actor)
		return env, nil
	case "instruments_list", "fields_list":
		res, aerr := s.handleProvider(op, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	case "catalog_list", "artifact_get", "storage_get", "lineage_get":
		res, aerr := s.handleCatalog(op, req.Params)
		if aerr != nil {
			return env, withReqID(aerr, reqID)
		}
		env.Result = res
		return env, nil
	}
	return env, withReqID(domain.Unavailable(op.ID), reqID)
}

func withReqID(e *domain.AppError, reqID string) *domain.AppError {
	e.RequestID = reqID
	return e
}

func (s *Service) capabilities(actor Actor) CapabilitiesResult {
	items := make([]CapabilityItem, 0, len(s.Registry.Order))
	for _, op := range s.Registry.All() {
		item := CapabilityItem{
			OperationID: op.ID,
			Right:       op.Right,
			Package:     op.Package,
			Implemented: op.Implemented,
		}
		switch {
		case !actor.HasRight(op.Right):
			item.Status = "unavailable"
			item.DisabledReason = "missing right: " + op.Right
		case !op.Implemented:
			item.Status = "unavailable"
			item.DisabledReason = "not yet implemented (package " + op.Package + ")"
		default:
			item.Status = "implemented"
		}
		items = append(items, item)
	}
	return CapabilitiesResult{Items: items}
}
