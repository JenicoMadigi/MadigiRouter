package protocol

import "strings"

// DeviceQuery is the machine identity the client sends with the catalog
// request. The first field is required by the document.
type DeviceQuery struct {
	SystemManufacturer string
	SystemModel        string
	SystemSku          string
	BaseBoardProduct   string
}

// wildcard reports whether a package field applies to every machine. The
// documented catalog has no wildcard, so the OTA service accepts an empty
// field or "*" as "any machine".
func wildcard(value string) bool {
	v := strings.TrimSpace(value)
	return v == "" || v == "*"
}

func sameFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// PackageMatches reports whether pkg targets the machine described by query.
// Hardware ids describe the driver detail of a package and do not take part
// in matching.
func PackageMatches(pkg Package, query DeviceQuery) bool {
	match := func(pkgValue, deviceValue string) bool {
		if wildcard(pkgValue) {
			return true
		}
		return deviceValue != "" && sameFold(pkgValue, deviceValue)
	}
	return match(pkg.SystemModel, query.SystemModel) &&
		match(pkg.SystemSku, query.SystemSku) &&
		match(pkg.BaseBoardProduct, query.BaseBoardProduct)
}

// ManufacturerMatches reports whether the package manufacturer applies to a
// machine from manufacturer. An empty or "*" package manufacturer matches all.
func ManufacturerMatches(pkgManufacturer, manufacturer string) bool {
	if wildcard(pkgManufacturer) {
		return true
	}
	return manufacturer != "" && sameFold(pkgManufacturer, manufacturer)
}
