package main

import (
	"fmt"
	"iptp/pkg/shared"
)

func main() {
	// Add new receiver dynamically
	bic := "EXTERNAL03"  // Receiver BIC code
	url := "http://203.0.113.50:8080/iptp/receive"  // Receiver IP/Domain
	
	shared.RegisterRoute(bic, url)
	fmt.Printf("Added route: %s -> %s\n", bic, url)
	
	// Test the route
	if route, err := shared.NextHop(bic); err == nil {
		fmt.Printf("Route confirmed: %s\n", route)
	} else {
		fmt.Printf("Route error: %v\n", err)
	}
}
