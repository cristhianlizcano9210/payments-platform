package vendors

import "fmt"

// Vendor defines the interface that every vendor must implement.
// To add a new vendor, create a new file implementing this interface
// and register it in the init() of that file using Register().
type Vendor interface {
	ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error)
}

// registry holds all registered vendors by name.
var registry = map[string]Vendor{}

// Register adds a vendor to the registry.
func Register(name string, v Vendor) {
	registry[name] = v
}

// Get returns a vendor by name.
func Get(name string) (Vendor, error) {
	v, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("vendor '%s' not found", name)
	}
	return v, nil
}
