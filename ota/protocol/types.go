package protocol

// AppConfig is the data of GET /manager-app-service/config/app.
type AppConfig struct {
	// Params are named values such as the official website links.
	Params map[string]string `json:"params"`
	// Language maps a language to the download URL of its language file.
	Language map[string]string `json:"language"`
}

// SystemTime is the data of GET /manager-app-service/system/time.
type SystemTime struct {
	ServerTimeUnixSeconds int64 `json:"serverTimeUnixSeconds"`
}

// CatalogGroup is one driver group of GET /manager-app-service/catalog/driver.
type CatalogGroup struct {
	DriverGroupID     string    `json:"driverGroupId"`
	DriverPackageList []Package `json:"driverPackageList"`
}

// Package is one entry of driverPackageList. Every field is required by the
// document; commandArgs and extensionId are nullable.
type Package struct {
	SystemModel        string   `json:"systemModel"`
	SystemSku          string   `json:"systemSku"`
	BaseBoardProduct   string   `json:"baseBoardProduct"`
	HardwareIDs        []string `json:"hardwareIds"`
	DisplayName        string   `json:"displayName"`
	PackageIdentity    string   `json:"packageIdentity"`
	PackageType        string   `json:"packageType"`
	ExtensionID        *string  `json:"extensionId"`
	DriverDate         string   `json:"driverDate"`
	DriverVersion      string   `json:"driverVersion"`
	InstallationMethod string   `json:"installationMethod"`
	EntryFile          string   `json:"entryFile"`
	CommandArgs        *string  `json:"commandArgs"`
	FileURL            string   `json:"fileUrl"`
	FileSize           int64    `json:"fileSize"`
	CheckSum           string   `json:"checkSum"`
}

// PresignedUpload is the data of GET .../oss/presignedUploadUrl.
type PresignedUpload struct {
	DirectoryCode string `json:"directoryCode"`
	FilePath      string `json:"filePath"`
	UploadURL     string `json:"uploadUrl"`
	ExpiresIn     int    `json:"expiresIn"`
}

// AppUpgradeReport is the body of POST /manager-app-service/upgrade/app.
type AppUpgradeReport struct {
	SystemManufacturer string  `json:"systemManufacturer"`
	SystemModel        string  `json:"systemModel"`
	SerialNumber       string  `json:"serialNumber"`
	AppVersion         string  `json:"appVersion"`
	Result             bool    `json:"result"`
	Description        *string `json:"description"`
}

// DriverUpgradeReport is the body of POST /manager-app-service/upgrade/driver.
type DriverUpgradeReport struct {
	SystemManufacturer string  `json:"systemManufacturer"`
	SystemModel        string  `json:"systemModel"`
	SerialNumber       string  `json:"serialNumber"`
	DisplayName        string  `json:"displayName"`
	PackageIdentity    string  `json:"packageIdentity"`
	DriverVersion      string  `json:"driverVersion"`
	Result             bool    `json:"result"`
	Description        *string `json:"description"`
}

// Heartbeat is the body of POST /manager-app-service/device/heartbeat.
type Heartbeat struct {
	SystemManufacturer string `json:"systemManufacturer"`
	SystemModel        string `json:"systemModel"`
	SerialNumber       string `json:"serialNumber"`
	AppVersion         string `json:"appVersion"`
}

// Feedback is the body of POST /manager-app-service/feedback/record.
type Feedback struct {
	SystemManufacturer string   `json:"systemManufacturer"`
	SystemModel        string   `json:"systemModel"`
	SerialNumber       string   `json:"serialNumber"`
	ContactInformation string   `json:"contactInformation,omitempty"`
	FeedbackType       string   `json:"feedbackType"`
	FeedbackDesc       string   `json:"feedbackDesc,omitempty"`
	Attachments        []string `json:"attachments,omitempty"`
	LogType            int      `json:"logType"`
	LogFiles           []string `json:"logFiles,omitempty"`
}

// UploadRequest is the body of POST
// /manager-admin-service/version/driver/upload.
type UploadRequest struct {
	ProjectCode        string   `json:"projectCode,omitempty"`
	SystemManufacturer string   `json:"systemManufacturer"`
	SystemModel        string   `json:"systemModel"`
	SystemSku          string   `json:"systemSku"`
	BaseBoardProduct   string   `json:"baseBoardProduct"`
	HardwareIDs        []string `json:"hardwareIds"`
	DriverGroupID      string   `json:"driverGroupId"`
	DisplayName        string   `json:"displayName"`
	PackageIdentity    string   `json:"packageIdentity"`
	PackageType        string   `json:"packageType"`
	ExtensionID        *string  `json:"extensionId"`
	DriverDate         string   `json:"driverDate"`
	DriverVersion      string   `json:"driverVersion"`
	InstallationMethod string   `json:"installationMethod"`
	EntryFile          string   `json:"entryFile"`
	CommandArgs        *string  `json:"commandArgs"`
	FilePath           string   `json:"filePath"`
	FileSize           int64    `json:"fileSize"`
	CheckSum           string   `json:"checkSum"`
	Remark             *string  `json:"remark,omitempty"`
}

// DriverGroupIDs is the documented enum of driverGroupId.
var DriverGroupIDs = []string{
	"chipset", "security", "graphics", "npu", "audio", "biometric", "wifi",
	"bluetooth", "camera", "sensor", "storage", "usb", "input",
	"software-components", "firmware", "other",
}

// InstallationMethods is the documented enum of installationMethod.
var InstallationMethods = []string{"powershell", "exe", "msi", "bat", "inf", "manual"}

// ValidDriverGroupID reports whether id is in the driverGroupId enum.
func ValidDriverGroupID(id string) bool {
	for _, v := range DriverGroupIDs {
		if v == id {
			return true
		}
	}
	return false
}

// ValidInstallationMethod reports whether method is in the enum.
func ValidInstallationMethod(method string) bool {
	for _, v := range InstallationMethods {
		if v == method {
			return true
		}
	}
	return false
}

// Field errors returned by ValidateUpload list what the caller must fix.
type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

// Validate checks the documented required fields and enums of an upload.
func (u UploadRequest) Validate() []FieldError {
	var errs []FieldError
	requireString := func(field, value string) {
		if value == "" {
			errs = append(errs, FieldError{field, "is required"})
		}
	}
	requireString("driverVersion", u.DriverVersion)
	requireString("driverDate", u.DriverDate)
	requireString("systemModel", u.SystemModel)
	requireString("driverGroupId", u.DriverGroupID)
	requireString("installationMethod", u.InstallationMethod)
	requireString("filePath", u.FilePath)
	requireString("checkSum", u.CheckSum)
	requireString("packageIdentity", u.PackageIdentity)
	requireString("packageType", u.PackageType)
	requireString("systemManufacturer", u.SystemManufacturer)
	requireString("baseBoardProduct", u.BaseBoardProduct)
	if u.DriverGroupID != "" && !ValidDriverGroupID(u.DriverGroupID) {
		errs = append(errs, FieldError{"driverGroupId", "is not a documented value"})
	}
	if u.InstallationMethod != "" && !ValidInstallationMethod(u.InstallationMethod) {
		errs = append(errs, FieldError{"installationMethod", "is not a documented value"})
	}
	if u.FileSize <= 0 {
		errs = append(errs, FieldError{"fileSize", "must be greater than 0"})
	}
	if u.CheckSum != "" && !ValidCheckSum(u.CheckSum) {
		errs = append(errs, FieldError{"checkSum", "must be 64 hexadecimal characters"})
	}
	if u.PackageIdentity != "" && !ValidCheckSum(u.PackageIdentity) {
		errs = append(errs, FieldError{"packageIdentity", "must be 64 lower-case hexadecimal characters"})
	}
	if u.DriverDate != "" && !ValidDate(u.DriverDate) {
		errs = append(errs, FieldError{"driverDate", "must be formatted as YYYY-MM-DD"})
	}
	return errs
}
