package vendors

func init() {
	Register("vendorA", &VendorA{})
}

type VendorA struct{}

func (v *VendorA) ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error) {
	return map[string]interface{}{"status": "success"}, nil
}
