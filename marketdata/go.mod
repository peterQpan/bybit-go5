module github.com/DawnKosmos/bybit-go5/marketdata

go 1.26.0

// WHY: Lokale Entwicklungsbindung an den Root-Checkout (01-architektur.md:7).
// Kein stiller Test gegen eine abweichende Upstream-Version; der Replace
// wird durch die Distributionsklaerung vor einem Release ersetzt.
replace github.com/DawnKosmos/bybit-go5 => ../

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
)
