package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/tobischo/gokeepasslib/v3"
	"golang.org/x/crypto/bcrypt"
)

// Service manages credential items, KDBX unlocking, TOTP generation, and settings.xml storage
type Service struct {
	mu                 sync.RWMutex
	items              []CredentialItem
	otpURIs            map[string]string
	dbPath             string
	keyFilePath        string
	password           string
	activationShortcut string
	savedPIN           string
	savedDBPath        string
	savedKeyFilePath   string
	savedPassword      string
	configWarning      string
	unlocked           bool
}

// NewService creates a new locked Service and loads saved non-secret preferences
func NewService() *Service {
	s := &Service{
		items:   []CredentialItem{},
		otpURIs: make(map[string]string),
	}
	s.loadPreferences()
	return s
}

func localPreferencesPath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exePath), "settings.xml"), nil
}

func userPreferencesPath() (string, error) {
	dir, err := appConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.xml"), nil
}

func resolveReadPreferencesPath(localPath, userPath string) string {
	if localPath != "" {
		if info, err := os.Stat(localPath); err == nil && !info.IsDir() {
			return localPath
		}
	}
	if userPath != "" {
		if info, err := os.Stat(userPath); err == nil && !info.IsDir() {
			return userPath
		}
	}
	if localPath != "" {
		return localPath
	}
	return userPath
}

func preferencesPath() (string, error) {
	localPath, localErr := localPreferencesPath()
	userPath, userErr := userPreferencesPath()
	if localErr != nil && userErr != nil {
		return "", localErr
	}
	return resolveReadPreferencesPath(localPath, userPath), nil
}

func defaultActivationShortcut() string {
	if runtime.GOOS == "darwin" {
		return "Cmd+Shift+Space"
	}
	return "Ctrl+Shift+Space"
}

func (s *Service) loadPreferences() {
	path, err := preferencesPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			def := defaultActivationShortcut()
			s.activationShortcut = def
			_ = writePreferences(AppPreferences{
				ActivationShortcut: def,
			})
		}
		return
	}
	var prefs AppPreferences
	if err := xml.Unmarshal(data, &prefs); err != nil {
		s.configWarning = "Saved settings.xml is invalid. Please review your settings."
		return
	}
	s.activationShortcut = strings.TrimSpace(prefs.ActivationShortcut)
	s.savedPIN = strings.TrimSpace(prefs.AppPIN)
	s.savedDBPath = strings.TrimSpace(prefs.DBPath)
	s.savedKeyFilePath = strings.TrimSpace(prefs.KeyFilePath)
	pw, err := deobfuscateSecret(prefs.DBPassword)
	if err != nil {
		s.configWarning = "Saved master password in settings.xml could not be decoded."
		return
	}
	s.savedPassword = pw
}

func (s *Service) savePreferencesLocked() error {
	return writePreferences(AppPreferences{
		ActivationShortcut: s.activationShortcut,
		AppPIN:             s.savedPIN,
		DBPath:             s.savedDBPath,
		KeyFilePath:        s.savedKeyFilePath,
		DBPassword:         obfuscateSecret(s.savedPassword),
	})
}

const obfuscatedPrefix = "enc:"

func obfuscationKey() [32]byte {
	return sha256.Sum256([]byte("keypass2::settings.xml::obfuscation::v1"))
}

func obfuscateSecret(plain string) string {
	if plain == "" {
		return ""
	}
	key := obfuscationKey()
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return plain
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return plain
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return plain
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return obfuscatedPrefix + base64.StdEncoding.EncodeToString(sealed)
}

func deobfuscateSecret(stored string) (string, error) {
	if !strings.HasPrefix(stored, obfuscatedPrefix) {
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, obfuscatedPrefix))
	if err != nil {
		return "", err
	}
	key := obfuscationKey()
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("corrupted obfuscated secret")
	}
	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func writePreferences(prefs AppPreferences) error {
	localPath, localErr := localPreferencesPath()
	userPath, userErr := userPreferencesPath()
	if localErr != nil && userErr != nil {
		return localErr
	}
	return writePreferencesWithFallback(localPath, userPath, prefs)
}

func writePreferencesWithFallback(localPath, userPath string, prefs AppPreferences) error {
	data, err := xml.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	content := append([]byte(xml.Header), data...)
	content = append(content, '\n')

	writeAt := func(path string) error {
		if path == "" {
			return errors.New("empty preferences path")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		return os.WriteFile(path, content, 0o600)
	}

	if err := writeAt(localPath); err == nil {
		return nil
	} else if userPath == "" {
		return err
	}
	return writeAt(userPath)
}

// SaveShortcut persists the activation shortcut in settings.xml
func (s *Service) SaveShortcut(shortcut string) error {
	s.mu.Lock()
	s.activationShortcut = strings.TrimSpace(shortcut)
	s.configWarning = ""
	err := s.savePreferencesLocked()
	s.mu.Unlock()
	return err
}

// GetActivationShortcut returns the persisted activation shortcut
func (s *Service) GetActivationShortcut() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activationShortcut
}

func appConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "KeyPass2"), nil
}

func isValidPIN(pin string) bool {
	return len(pin) >= 4 && len(pin) <= 6
}

func hashPIN(pin string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func verifyPINHash(pin, stored string) bool {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return false
	}
	// Support $2a$, $2b$, and PHP-style $2y$ prefixes.
	if strings.HasPrefix(stored, "$2y$") {
		stored = "$2a$" + stored[4:]
	}
	return bcrypt.CompareHashAndPassword([]byte(stored), []byte(pin)) == nil
}

// SaveDatabase verifies the KeePass .kdbx database, unlocks it in memory, and saves settings.xml.
func (s *Service) SaveDatabase(dbPath, password, keyFilePath string) error {
	if err := s.ReadDatabase(dbPath, password, keyFilePath); err != nil {
		return err
	}

	s.mu.Lock()
	s.savedDBPath = s.dbPath
	s.savedKeyFilePath = s.keyFilePath
	s.savedPassword = s.password
	s.configWarning = ""
	err := s.savePreferencesLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}

	if dir, err := appConfigDir(); err == nil {
		_ = os.Remove(filepath.Join(dir, "vault.enc"))
		_ = os.Remove(filepath.Join(dir, "config.json"))
	}
	return nil
}

// UpdatePIN sets or changes the App PIN in settings.xml.
func (s *Service) UpdatePIN(currentPin, newPin string) error {
	if !isValidPIN(newPin) {
		return errors.New("PIN must be 4 to 6 characters")
	}
	hashed, err := hashPIN(newPin)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.unlocked && s.savedPIN != "" && !verifyPINHash(currentPin, s.savedPIN) {
		return errors.New("Incorrect PIN")
	}
	s.savedPIN = hashed
	return s.savePreferencesLocked()
}

// RemovePIN clears the App PIN in settings.xml so the vault auto-unlocks on startup.
func (s *Service) RemovePIN(currentPin string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.unlocked && s.savedPIN != "" && !verifyPINHash(currentPin, s.savedPIN) {
		return errors.New("Incorrect PIN")
	}
	s.savedPIN = ""
	return s.savePreferencesLocked()
}

// TryAutoUnlock opens the saved KeePass database on startup when no App PIN is set.
func (s *Service) TryAutoUnlock() error {
	s.mu.RLock()
	pin := s.savedPIN
	dbPath := s.savedDBPath
	keyFilePath := s.savedKeyFilePath
	password := s.savedPassword
	s.mu.RUnlock()

	if pin != "" || dbPath == "" || (password == "" && keyFilePath == "") {
		return nil
	}
	return s.ReadDatabase(dbPath, password, keyFilePath)
}

// Unlock verifies the App PIN against settings.xml and opens the saved KeePass database.
func (s *Service) Unlock(pin string) error {
	if !isValidPIN(pin) {
		return errors.New("PIN must be 4 to 6 characters")
	}

	s.mu.RLock()
	savedPIN := s.savedPIN
	dbPath := s.savedDBPath
	keyFilePath := s.savedKeyFilePath
	password := s.savedPassword
	s.mu.RUnlock()

	if savedPIN != "" && !verifyPINHash(pin, savedPIN) {
		return errors.New("Incorrect PIN")
	}

	if dbPath != "" {
		if err := s.ReadDatabase(dbPath, password, keyFilePath); err != nil {
			return fmt.Errorf("PIN verified, but failed to open KeePass database (master password or keyfile may have changed). Open KeePass Database to update: %w", err)
		}
	}

	s.mu.Lock()
	s.unlocked = true
	s.mu.Unlock()
	return nil
}

// ReadDatabase opens and decrypts the KeePass .kdbx database using password and/or keyfile
func (s *Service) ReadDatabase(dbPath, password, keyFilePath string) error {
	dbPath = strings.TrimSpace(dbPath)
	keyFilePath = strings.TrimSpace(keyFilePath)

	if dbPath == "" {
		return errors.New("Database file path is required")
	}
	if password == "" && keyFilePath == "" {
		return errors.New("Master password or keyfile is required")
	}

	var creds *gokeepasslib.DBCredentials
	var err error
	switch {
	case password != "" && keyFilePath != "":
		creds, err = gokeepasslib.NewPasswordAndKeyCredentials(password, keyFilePath)
	case password != "":
		creds = gokeepasslib.NewPasswordCredentials(password)
	default:
		creds, err = gokeepasslib.NewKeyCredentials(keyFilePath)
	}
	if err != nil {
		return fmt.Errorf("Failed to load credentials: %w", err)
	}

	f, err := os.Open(dbPath)
	if err != nil {
		return fmt.Errorf("Failed to open database: %w", err)
	}
	defer f.Close()

	db := gokeepasslib.NewDatabase()
	db.Credentials = creds

	if err := gokeepasslib.NewDecoder(f).Decode(db); err != nil {
		return fmt.Errorf("Failed to decrypt database: %w", err)
	}
	if err := db.UnlockProtectedEntries(); err != nil {
		return fmt.Errorf("Failed to unlock protected entries: %w", err)
	}

	var recycleBinUUID gokeepasslib.UUID
	hasRecycleBin := false
	if db.Content != nil && db.Content.Meta != nil && db.Content.Meta.RecycleBinEnabled.Bool {
		recycleBinUUID = db.Content.Meta.RecycleBinUUID
		hasRecycleBin = true
	}

	var items []CredentialItem
	otpURIs := make(map[string]string)
	notes := make(map[string]string)
	customIcons := make(map[gokeepasslib.UUID]string)
	if db.Content != nil && db.Content.Meta != nil {
		for _, ci := range db.Content.Meta.CustomIcons {
			if data := strings.TrimSpace(ci.Data); data != "" {
				customIcons[ci.UUID] = "data:image/png;base64," + data
			}
		}
	}

	if db.Content != nil && db.Content.Root != nil {
		isSingleRoot := len(db.Content.Root.Groups) == 1
		for _, g := range db.Content.Root.Groups {
			collectGroupEntries(g, isSingleRoot, nil, hasRecycleBin, recycleBinUUID, customIcons, &items, otpURIs, notes)
		}
	}

	resolveFieldReferences(items, otpURIs, notes)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = items
	s.otpURIs = otpURIs
	s.dbPath = dbPath
	s.keyFilePath = keyFilePath
	s.password = password
	s.unlocked = true

	return nil
}

const uncategorizedCategory = "Uncategorized"

var keepassIconMap = map[int64]string{
	0:  "key",
	1:  "globe-network",
	2:  "warning-sign",
	3:  "server",
	4:  "pin",
	5:  "chat",
	6:  "cube",
	7:  "document",
	8:  "globe",
	9:  "person",
	10: "endorsed",
	11: "camera",
	12: "mobile-phone",
	13: "key",
	14: "flash",
	15: "print",
	16: "star",
	17: "disc",
	18: "desktop",
	19: "envelope",
	20: "cog",
	21: "clipboard",
	22: "new-object",
	23: "desktop",
	24: "lightning",
	25: "inbox",
	26: "floppy-disk",
	27: "drive-time",
	28: "help",
	29: "console",
	30: "console",
	31: "print",
	32: "applications",
	33: "play",
	34: "wrench",
	35: "globe-network",
	36: "archive",
	37: "credit-card",
	38: "desktop",
	39: "time",
	40: "search",
	41: "flag",
	42: "chip",
	43: "trash",
	44: "annotation",
	45: "ban-circle",
	46: "info-sign",
	47: "box",
	48: "folder-close",
	49: "folder-open",
	50: "folder-shared",
	51: "unlock",
	52: "lock",
	53: "tick-circle",
	54: "edit",
	55: "media",
	56: "book",
	57: "th-list",
	58: "id-number",
	59: "build",
	60: "home",
	61: "star",
	62: "code",
	63: "highlight",
	64: "cell-tower",
	65: "manual",
	66: "dollar",
	67: "badge",
	68: "mobile-phone",
}

func resolveIcon(iconID int64, customIconUUID gokeepasslib.UUID, customIcons map[gokeepasslib.UUID]string, fallback string) string {
	if uri, ok := customIcons[customIconUUID]; ok {
		return uri
	}
	if name, ok := keepassIconMap[iconID]; ok {
		return name
	}
	return fallback
}

func collectGroupEntries(
	g gokeepasslib.Group,
	isSingleRoot bool,
	parentPath []string,
	hasRecycleBin bool,
	recycleBinUUID gokeepasslib.UUID,
	customIcons map[gokeepasslib.UUID]string,
	items *[]CredentialItem,
	otpURIs map[string]string,
	notes map[string]string,
) {
	if hasRecycleBin && g.UUID == recycleBinUUID {
		return
	}

	currentPath := parentPath
	name := strings.TrimSpace(g.Name)
	if !isSingleRoot && name != "" {
		currentPath = append(append([]string(nil), parentPath...), name)
	}

	category := uncategorizedCategory
	groupPath := uncategorizedCategory
	if len(currentPath) > 0 {
		category = currentPath[0]
		groupPath = strings.Join(currentPath, " / ")
	}

	groupIcon := "folder-open"
	if uri, ok := customIcons[g.CustomIconUUID]; ok {
		groupIcon = uri
	} else if g.IconID != 0 && g.IconID != 48 && g.IconID != 49 {
		groupIcon = resolveIcon(g.IconID, g.CustomIconUUID, customIcons, "folder-open")
	}

	for _, e := range g.Entries {
		id := hex.EncodeToString(e.UUID[:])
		otpRaw := extractOTPRaw(&e)
		if otpRaw != "" {
			otpURIs[id] = otpRaw
		}

		if note := e.GetContent("Notes"); note != "" {
			notes[id] = note
		}

		*items = append(*items, CredentialItem{
			ID:        id,
			Title:     e.GetTitle(),
			Username:  e.GetContent("UserName"),
			Password:  e.GetPassword(),
			URL:       e.GetContent("URL"),
			Category:  category,
			GroupPath: groupPath,
			GroupIcon: groupIcon,
			Icon:      resolveIcon(e.IconID, e.CustomIconUUID, customIcons, "key"),
			OTP:       generateTOTPCode(otpRaw),
		})
	}

	for _, sub := range g.Groups {
		collectGroupEntries(sub, false, currentPath, hasRecycleBin, recycleBinUUID, customIcons, items, otpURIs, notes)
	}
}

var fieldRefPattern = regexp.MustCompile(`(?i)\{REF:([TUPANI])@([TUPANI]):([^}]+)\}`)

func resolveFieldReferences(items []CredentialItem, otpURIs, notes map[string]string) {
	byID := make(map[string]int, len(items))
	for i := range items {
		byID[strings.ToLower(items[i].ID)] = i
	}

	getField := func(idx int, field byte) string {
		it := &items[idx]
		switch field {
		case 'T':
			return it.Title
		case 'U':
			return it.Username
		case 'P':
			return it.Password
		case 'A':
			return it.URL
		case 'N':
			return notes[it.ID]
		case 'I':
			return strings.ToUpper(it.ID)
		default:
			return ""
		}
	}

	findEntry := func(searchIn byte, text string) int {
		if searchIn == 'I' {
			if idx, ok := byID[strings.ToLower(strings.TrimSpace(text))]; ok {
				return idx
			}
			return -1
		}
		needle := strings.ToLower(text)
		for i := range items {
			if strings.Contains(strings.ToLower(getField(i, searchIn)), needle) {
				return i
			}
		}
		return -1
	}

	var resolveText func(val string, depth int) string
	resolveText = func(val string, depth int) string {
		if depth >= 10 || !strings.Contains(strings.ToUpper(val), "{REF:") {
			return val
		}
		return fieldRefPattern.ReplaceAllStringFunc(val, func(match string) string {
			sub := fieldRefPattern.FindStringSubmatch(match)
			if len(sub) != 4 {
				return match
			}
			wanted := strings.ToUpper(sub[1])[0]
			searchIn := strings.ToUpper(sub[2])[0]
			targetIdx := findEntry(searchIn, sub[3])
			if targetIdx < 0 {
				return match
			}
			return resolveText(getField(targetIdx, wanted), depth+1)
		})
	}

	for i := range items {
		items[i].Title = resolveText(items[i].Title, 0)
		items[i].Username = resolveText(items[i].Username, 0)
		items[i].Password = resolveText(items[i].Password, 0)
		items[i].URL = resolveText(items[i].URL, 0)
		if rawOTP, ok := otpURIs[items[i].ID]; ok {
			resolvedOTP := resolveText(rawOTP, 0)
			if resolvedOTP != rawOTP {
				otpURIs[items[i].ID] = resolvedOTP
				items[i].OTP = generateTOTPCode(resolvedOTP)
			}
		}
	}
}

func extractOTPRaw(e *gokeepasslib.Entry) string {
	return extractKeePassTimeOTP(e)
}

var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// extractKeePassTimeOTP reads KeePass 2.x native TimeOtp-* fields and normalizes them into an otpauth:// URI.
func extractKeePassTimeOTP(e *gokeepasslib.Entry) string {
	var secretBase32 string

	if val := strings.TrimSpace(e.GetContent("TimeOtp-Secret-Base32")); val != "" {
		if strings.Contains(strings.ToUpper(val), "{REF:") {
			secretBase32 = val
		} else {
			secretBase32 = strings.ToUpper(strings.ReplaceAll(val, " ", ""))
		}
	} else if val := e.GetContent("TimeOtp-Secret"); val != "" {
		secretBase32 = base32NoPad.EncodeToString([]byte(val))
	} else if val := strings.TrimSpace(e.GetContent("TimeOtp-Secret-Hex")); val != "" {
		cleaned := strings.ReplaceAll(val, " ", "")
		if rawBytes, err := hex.DecodeString(cleaned); err == nil && len(rawBytes) > 0 {
			secretBase32 = base32NoPad.EncodeToString(rawBytes)
		}
	} else if val := strings.TrimSpace(e.GetContent("TimeOtp-Secret-Base64")); val != "" {
		cleaned := strings.ReplaceAll(val, " ", "")
		if rawBytes, err := base64.StdEncoding.DecodeString(cleaned); err == nil && len(rawBytes) > 0 {
			secretBase32 = base32NoPad.EncodeToString(rawBytes)
		}
	}

	if secretBase32 == "" {
		return ""
	}

	params := url.Values{}
	if periodStr := strings.TrimSpace(e.GetContent("TimeOtp-Period")); periodStr != "" {
		if period, err := strconv.Atoi(periodStr); err == nil && period > 0 {
			params.Set("period", strconv.Itoa(period))
		}
	}
	if lengthStr := strings.TrimSpace(e.GetContent("TimeOtp-Length")); lengthStr != "" {
		if digits, err := strconv.Atoi(lengthStr); err == nil && digits > 0 {
			params.Set("digits", strconv.Itoa(digits))
		}
	}
	if alg := normalizeKeePassOTPAlgorithm(e.GetContent("TimeOtp-Algorithm")); alg != "" {
		params.Set("algorithm", alg)
	}

	// Keep {REF:...} unescaped so resolveFieldReferences can expand it before TOTP generation.
	query := "secret=" + secretBase32
	if encoded := params.Encode(); encoded != "" {
		query += "&" + encoded
	}
	return "otpauth://totp/KeePass?" + query
}

func normalizeKeePassOTPAlgorithm(alg string) string {
	switch strings.ToUpper(strings.TrimSpace(alg)) {
	case "HMAC-SHA-1", "HMAC-SHA1", "SHA-1", "SHA1":
		return "SHA1"
	case "HMAC-SHA-256", "HMAC-SHA256", "SHA-256", "SHA256":
		return "SHA256"
	case "HMAC-SHA-512", "HMAC-SHA512", "SHA-512", "SHA512":
		return "SHA512"
	default:
		return ""
	}
}

func generateTOTPCode(raw string) string {
	if raw == "" {
		return ""
	}
	now := time.Now()
	if strings.HasPrefix(strings.ToLower(raw), "otpauth://") {
		key, err := otp.NewKeyFromURL(raw)
		if err != nil {
			return ""
		}
		secret := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(key.Secret()), " ", ""))
		code, err := totp.GenerateCodeCustom(secret, now, totp.ValidateOpts{
			Period:    uint(key.Period()),
			Digits:    key.Digits(),
			Algorithm: key.Algorithm(),
		})
		if err != nil {
			return ""
		}
		return code
	}

	// Fallback if raw base32 secret was stored directly
	secret := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""))
	code, err := totp.GenerateCode(secret, now)
	if err != nil {
		return ""
	}
	return code
}

// Lock clears decrypted credentials and secrets from memory
func (s *Service) Lock() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = []CredentialItem{}
	s.otpURIs = make(map[string]string)
	s.dbPath = ""
	s.keyFilePath = ""
	s.password = ""
	s.unlocked = false
}

// Reload re-reads and decrypts the currently unlocked .kdbx database from disk
func (s *Service) Reload() error {
	s.mu.RLock()
	dbPath := s.dbPath
	password := s.password
	keyFilePath := s.keyFilePath
	if dbPath == "" {
		dbPath = s.savedDBPath
		password = s.savedPassword
		keyFilePath = s.savedKeyFilePath
	}
	s.mu.RUnlock()

	if dbPath == "" {
		return errors.New("No KeePass database configured")
	}
	return s.ReadDatabase(dbPath, password, keyFilePath)
}

func (s *Service) validateConfig() string {
	var errs []string
	if s.configWarning != "" {
		errs = append(errs, s.configWarning)
	}
	dbPath := s.dbPath
	if dbPath == "" {
		dbPath = s.savedDBPath
	}
	if dbPath != "" {
		if info, err := os.Stat(dbPath); err != nil || info.IsDir() {
			errs = append(errs, fmt.Sprintf("KeePass database not found at %q. Please update it in KeePass Database settings.", dbPath))
		}
	}
	return strings.Join(errs, " ")
}

// GetStatus returns current vault config and lock state
func (s *Service) GetStatus() VaultStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dbPath := s.dbPath
	keyFilePath := s.keyFilePath
	password := s.password
	if dbPath == "" {
		dbPath = s.savedDBPath
		keyFilePath = s.savedKeyFilePath
		password = s.savedPassword
	}

	return VaultStatus{
		Configured:         dbPath != "",
		PinConfigured:      s.savedPIN != "",
		Unlocked:           s.unlocked,
		DBPath:             dbPath,
		KeyFilePath:        keyFilePath,
		Password:           password,
		ActivationShortcut: s.activationShortcut,
		ConfigError:        s.validateConfig(),
		ItemCount:          len(s.items),
	}
}

// GetCredentials returns a snapshot of all credential entries with refreshed TOTP codes
func (s *Service) GetCredentials() []CredentialItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]CredentialItem, len(s.items))
	for i, item := range s.items {
		if raw, ok := s.otpURIs[item.ID]; ok {
			item.OTP = generateTOTPCode(raw)
		}
		result[i] = item
	}
	return result
}

// SearchCredentials filters credentials by multi-word tokens across title, username, url, or groupPath
func (s *Service) SearchCredentials(query string) []CredentialItem {
	items := s.GetCredentials()

	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(tokens) == 0 {
		return items
	}

	var filtered []CredentialItem
	for _, item := range items {
		haystack := strings.ToLower(item.Title + " " + item.Username + " " + item.URL + " " + item.GroupPath)
		ok := true
		for _, tok := range tokens {
			if !strings.Contains(haystack, tok) {
				ok = false
				break
			}
		}
		if ok {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
