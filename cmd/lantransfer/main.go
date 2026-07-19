// Command lantransfer is the entrypoint for LanTransfer, a LAN file-transfer
// application. This is an early scaffold: startup wiring (discovery, transport,
// transfer, storage, and eventually the GUI) will be assembled here as each
// package is implemented.
package main

import "fmt"

const version = "v0.1.0-dev"

func main() {
	fmt.Printf("LanTransfer %s (scaffold, no transfer functionality yet)\n", version)
}
