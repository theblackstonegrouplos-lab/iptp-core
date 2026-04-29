package shared

import "errors"

var ErrRouteNotFound = errors.New("route not found")

// RoutingTable maps BIC code to the corresponding destination URL safely.
// In a real environment, this might query an external service or cached database.
var RoutingTable = map[string]string{
	"BANKA":     "http://nodeA:8080/iptp/receive",
	"BANKB":     "http://nodeB:8080/iptp/receive",
	"HUB":       "http://hub:8080/iptp/clear",
	"HBUKGB4B":  "http://nodeA:8080/iptp/receive",
	"BNINIDJA":  "http://nodeB:8080/iptp/receive",
	"CHASGB2L":  "http://nodeA:8080/iptp/receive",
	// External receivers - Add real server IPs here
	"EXTERNAL01": "http://192.168.1.100:8080/iptp/receive",
	"EXTERNAL02": "https://api.partner-bank.com/iptp/receive",
}

// NextHop dynamically and securely resolves the URL, removing hardcodes.
func NextHop(bic string) (string, error) {
	if url, exists := RoutingTable[bic]; exists {
		return url, nil
	}
	return "", ErrRouteNotFound
}

// RegisterRoute allows modifying routes dynamically without restarting.
func RegisterRoute(bic, url string) {
	RoutingTable[bic] = url
}
