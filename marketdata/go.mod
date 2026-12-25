module github.com/DawnKosmos/bybit-go5/marketdata

go 1.21

// WHY: Lokale Entwicklungsbindung an den Root-Checkout (01-architektur.md:7).
// Kein stiller Test gegen eine abweichende Upstream-Version; der Replace
// wird durch die Distributionsklaerung vor einem Release ersetzt.
replace github.com/DawnKosmos/bybit-go5 => ../
