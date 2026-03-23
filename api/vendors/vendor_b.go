package vendors

func init() {
	Register("vendorB", &VendorB{})
}

type VendorB struct{}

func (v *VendorB) ProcessTransfer(amount float64, txhash string) (map[string]interface{}, error) {
	return map[string]interface{}{"status": "pending"}, nil
}
