package client

import (
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// Identity describes the machine the OTA client runs on. The catalog request
// sends systemManufacturer, systemModel, systemSku and baseBoardProduct; the
// serial number is only sent when the user allows sharing it.
type Identity struct {
	SystemManufacturer string `json:"system_manufacturer"`
	SystemModel        string `json:"system_model"`
	SystemSku          string `json:"system_sku"`
	BaseBoardProduct   string `json:"base_board_product"`
	SerialNumber       string `json:"serial_number,omitempty"`
}

// DetectIdentity reads the machine identity of the current platform.
func DetectIdentity() Identity {
	id := detectIdentity()
	id.SystemManufacturer = strings.TrimSpace(id.SystemManufacturer)
	id.SystemModel = strings.TrimSpace(id.SystemModel)
	id.SystemSku = strings.TrimSpace(id.SystemSku)
	id.BaseBoardProduct = strings.TrimSpace(id.BaseBoardProduct)
	id.SerialNumber = strings.TrimSpace(id.SerialNumber)
	if id.SystemManufacturer == "" {
		id.SystemManufacturer = "Unknown"
	}
	return id
}

// Query is the documented catalog query of the machine.
func (i Identity) Query() protocol.DeviceQuery {
	return protocol.DeviceQuery{
		SystemManufacturer: i.SystemManufacturer,
		SystemModel:        i.SystemModel,
		SystemSku:          i.SystemSku,
		BaseBoardProduct:   i.BaseBoardProduct,
	}
}

// View masks the serial number for the UI.
type IdentityView struct {
	SystemManufacturer string `json:"system_manufacturer"`
	SystemModel        string `json:"system_model"`
	SystemSku          string `json:"system_sku"`
	BaseBoardProduct   string `json:"base_board_product"`
	SerialNumberSet    bool   `json:"serial_number_set"`
}

// View returns the display form of the identity.
func (i Identity) View() IdentityView {
	return IdentityView{
		SystemManufacturer: i.SystemManufacturer,
		SystemModel:        i.SystemModel,
		SystemSku:          i.SystemSku,
		BaseBoardProduct:   i.BaseBoardProduct,
		SerialNumberSet:    i.SerialNumber != "",
	}
}
