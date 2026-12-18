package vault

import "encoding/xml"

// CredentialItem represents an entry in the quick-access vault
type CredentialItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Username string `json:"username"`
	Password string `json:"password"`
	URL       string `json:"url"`
	Category  string `json:"category"`
	GroupPath string `json:"groupPath"`
	GroupIcon string `json:"groupIcon,omitempty"`
	Icon      string `json:"icon,omitempty"`
	OTP       string `json:"otp,omitempty"`
}

// AppPreferences stores application settings and database config in settings.xml
type AppPreferences struct {
	XMLName            xml.Name `xml:"Settings"`
	ActivationShortcut string   `xml:"ActivationShortcut,omitempty"`
	AppPIN             string   `xml:"AppPIN,omitempty"`
	DBPath             string   `xml:"DBPath,omitempty"`
	KeyFilePath        string   `xml:"KeyFilePath,omitempty"`
	DBPassword         string   `xml:"DBPassword,omitempty"`
}

// VaultStatus reports the current database configuration and lock state
type VaultStatus struct {
	Configured         bool   `json:"configured"`
	PinConfigured      bool   `json:"pinConfigured"`
	Unlocked           bool   `json:"unlocked"`
	DBPath             string `json:"dbPath"`
	KeyFilePath        string `json:"keyFilePath"`
	Password           string `json:"password,omitempty"`
	ActivationShortcut string `json:"activationShortcut,omitempty"`
	ConfigError        string `json:"configError,omitempty"`
	ItemCount          int    `json:"itemCount"`
}
