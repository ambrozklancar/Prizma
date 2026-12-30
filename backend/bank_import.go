package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxBankDocumentSize = 12 << 20

// importCandidate keeps the row number of the source file, so an issue always
// points to the line the user can actually find.
type importCandidate struct {
	Row int
	Transaction
}

type importedBankFile struct {
	Name string
	Data []byte
	Hash string
}

// The bank import is made for the administrator's bank, so other users neither
// see nor reach it. They import their transactions from CSV.
func (s *memoryStore) mayImportBankDocuments(w http.ResponseWriter) bool {
	s.mu.RLock()
	admin := s.profile.IsAdmin
	s.mu.RUnlock()
	if admin {
		return true
	}
	writeError(w, http.StatusForbidden, "Uvoz bančnih dokumentov je dovoljen samo skrbniku.")
	return false
}

func readUploadedBankFile(w http.ResponseWriter, r *http.Request, extension string) (importedBankFile, bool) {
	if err := r.ParseMultipartForm(maxBankDocumentSize); err != nil {
		writeError(w, http.StatusBadRequest, "Datoteka je prevelika ali ni veljaven obrazec.")
		return importedBankFile{}, false
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Izberi datoteko za uvoz.")
		return importedBankFile{}, false
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(header.Filename), extension) {
		writeError(w, http.StatusUnprocessableEntity, "Izbrana datoteka ni pravilnega tipa.")
		return importedBankFile{}, false
	}
	data, err := io.ReadAll(io.LimitReader(file, maxBankDocumentSize+1))
	if err != nil || len(data) > maxBankDocumentSize {
		writeError(w, http.StatusBadRequest, "Datoteke ni bilo mogoče prebrati ali je prevelika.")
		return importedBankFile{}, false
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	return importedBankFile{Name: filepath.Base(header.Filename), Data: data, Hash: hash}, true
}

func archiveRoot() string {
	if configured := strings.TrimSpace(os.Getenv("BANK_ARCHIVE_ROOT")); configured != "" {
		return configured
	}
	return filepath.Join("backend", "data", "documents")
}

func archiveBankDocument(source string, item importedBankFile) (string, error) {
	if source != "OTP" {
		return "", fmt.Errorf("neznan vir dokumenta")
	}
	directory := filepath.Join(archiveRoot(), source)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", err
	}
	stamp := time.Now().Format("2006-01-02")
	name := fmt.Sprintf("%s-%s-%s%s", strings.ToLower(source), stamp, item.Hash[:12], strings.ToLower(filepath.Ext(item.Name)))
	path := filepath.Join(directory, name)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if err := os.WriteFile(path, item.Data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (s *memoryStore) recordBankDocument(item importedBankFile, source, storagePath string) error {
	if s.database == nil {
		return nil
	}
	_, err := s.database.Exec(`INSERT IGNORE INTO bank_documents (user_id,source,file_hash,original_name,storage_path) VALUES (?,?,?,?,?)`, s.profile.ID, source, item.Hash, item.Name, storagePath)
	return err
}

// normalizeDecimal turns "1.234,56", "1,234.56" and "0,42" into a number with a
// decimal dot. An empty value means zero.
func normalizeDecimal(value string) string {
	value = strings.NewReplacer(" ", "", "\u00a0", "").Replace(strings.TrimSpace(value))
	if value == "" {
		return "0"
	}
	if strings.Count(value, ",") == 1 && strings.Count(value, ".") >= 1 && strings.LastIndex(value, ",") > strings.LastIndex(value, ".") {
		value = strings.ReplaceAll(value, ".", "")
		value = strings.ReplaceAll(value, ",", ".")
	} else if strings.Count(value, ",") == 1 && !strings.Contains(value, ".") {
		// OTP PDFs use a decimal comma even for amounts below one euro (e.g. 0,42).
		value = strings.ReplaceAll(value, ",", ".")
	} else {
		value = strings.ReplaceAll(value, ",", "")
	}
	return value
}

func (s *memoryStore) ensureCategoryLocked(name, kind string) {
	for i, category := range s.categories {
		if strings.EqualFold(category.Name, name) {
			// A hidden category is shown again; names are unique for each user.
			if category.Type == kind {
				s.categories[i].Active = true
			}
			return
		}
	}
	color := "#64748b"
	if kind == "income" {
		color = "#16a072"
	}
	s.categories = append(s.categories, Category{ID: s.nextCategoryID, Name: name, Type: kind, Color: color, Active: true, Order: len(s.categories) + 1})
	s.nextCategoryID++
}

// prepareImportedLocked uses the user's own names of categories and instruments.
func (s *memoryStore) prepareImportedLocked(item *Transaction) {
	if item.Type == "investment" || item.Type == "transfer" {
		item.Category = categoryNameForType(s.categories, item.Type, item.Category)
	}
	if item.Type == "investment" && item.AssetISIN != "" {
		for _, asset := range s.assets {
			if asset.ISIN != "" && strings.EqualFold(asset.ISIN, item.AssetISIN) {
				item.Asset = asset.Name
				break
			}
		}
	}
	normalizeTransaction(item)
}

func (s *memoryStore) importCandidatesLocked(items []importCandidate) transactionImportResult {
	result := transactionImportResult{Total: len(items), Issues: []transactionImportIssue{}, Transactions: []Transaction{}}
	known := map[string]struct{}{}
	for _, item := range s.transactions {
		if key := transactionImportExternalKey(item); key != "" {
			known[key] = struct{}{}
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, candidate := range items {
		item := candidate.Transaction
		s.prepareImportedLocked(&item)
		err := validateTransaction(item)
		if err == nil {
			err = s.validateImportReferencesLocked(item)
		}
		if err != nil {
			result.Invalid++
			result.Issues = append(result.Issues, transactionImportIssue{Row: candidate.Row, Message: err.Error()})
			continue
		}
		key := transactionImportExternalKey(item)
		if key != "" {
			if _, exists := known[key]; exists {
				result.Skipped++
				continue
			}
		}
		item.ID = s.nextID
		s.nextID++
		item.CreatedAt, item.UpdatedAt = now, now
		s.transactions = append([]Transaction{item}, s.transactions...)
		result.Imported++
		result.Transactions = append(result.Transactions, item)
		if key != "" {
			known[key] = struct{}{}
		}
	}
	if result.Imported > 0 {
		s.recalculateBalancesLocked()
	}
	return result
}

var otpDate = regexp.MustCompile(`\d{2}\.\d{2}\.\d{4}`)
var otpID = regexp.MustCompile(`\b\d{10}\b`)
var otpAmount = regexp.MustCompile(`[0-9.]+,[0-9]{2}`)
var otpRowStart = regexp.MustCompile(`^\s*\d{2}\.\d{2}\.\d{4}\b`)

func normalizeOTPText(value string) string {
	value = strings.NewReplacer("č", "c", "Č", "c", "š", "s", "Š", "s", "ž", "z", "Ž", "z").Replace(value)
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func otpCandidates(text, account string) []importCandidate {
	items := []importCandidate{}
	// OTP breaks long descriptions over a second physical PDF-text line.  Process
	// a whole statement row so e.g. "... OSEBNEGA" + "RAČUNA" still matches.
	rows := []string{}
	current := ""
	for _, line := range strings.Split(text, "\n") {
		if otpRowStart.MatchString(line) {
			if current != "" {
				rows = append(rows, current)
			}
			current = line
			continue
		}
		if current != "" {
			current += " " + strings.TrimSpace(line)
		}
	}
	if current != "" {
		rows = append(rows, current)
	}
	for rowIndex, line := range rows {
		normalized := normalizeOTPText(line)
		kind := ""
		switch {
		case strings.Contains(normalized, "nakazilo plac na osr"):
			kind = "salary"
		case strings.Contains(normalized, "eb - provizija za placilo upn"):
			kind = "payment_fee"
		case strings.Contains(normalized, "mesecni stroski vodenja"):
			kind = "account_fee"
		case strings.Contains(normalized, "vodenje eb"):
			kind = "eb_account_fee"
		}
		if kind == "" {
			continue
		}
		dates, ids, amounts := otpDate.FindAllString(line, -1), otpID.FindAllString(line, -1), otpAmount.FindAllString(line, -1)
		if len(dates) == 0 || len(ids) == 0 || len(amounts) == 0 {
			continue
		}
		date, err := time.Parse("02.01.2006", dates[0])
		if err != nil {
			continue
		}
		amount, err := parseMoney(normalizeDecimal(amounts[0]))
		if err != nil {
			continue
		}
		item := Transaction{ExternalID: "otp:" + ids[0], Date: date.Format("2006-01-02"), Account: account, Amount: amount, Currency: "EUR", Source: "otp_pdf_import"}
		switch kind {
		case "salary":
			item.Type, item.Category, item.Note = "income", "Prihodek", "Plača"
		case "payment_fee":
			item.Type, item.Category, item.Note = "expense", "Bančne storitve", "Provizija za plačilo"
		case "account_fee":
			item.Type, item.Category, item.Note = "expense", "Bančne storitve", "Vodenje računa"
		case "eb_account_fee":
			item.Type, item.Category, item.Note = "expense", "Bančne storitve", "Vodenje EB"
		}
		items = append(items, importCandidate{Row: rowIndex + 1, Transaction: item})
	}
	return items
}

func extractPDFText(data []byte) (string, error) {
	file, err := os.CreateTemp("", "prizma-otp-*.pdf")
	if err != nil {
		return "", err
	}
	path := file.Name()
	defer os.Remove(path)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return "", err
	}
	file.Close()
	command := exec.Command("pdftotext", "-layout", path, "-")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("PDF-ja ni bilo mogoče prebrati")
	}
	return string(output), nil
}

func (s *memoryStore) importOTPPDF(w http.ResponseWriter, r *http.Request) {
	if !s.mayImportBankDocuments(w) {
		return
	}
	item, ok := readUploadedBankFile(w, r, ".pdf")
	if !ok {
		return
	}
	s.mu.RLock()
	settings := s.importSettingsLocked()
	account := s.accountNameLocked(settings.StatementAccount)
	s.mu.RUnlock()
	if account == "" {
		writeError(w, http.StatusUnprocessableEntity, "Najprej v profilu izberi račun za izpisek OTP.")
		return
	}
	text, err := extractPDFText(item.Data)
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	items := otpCandidates(text, account)
	if len(items) == 0 {
		writeError(w, 422, "Na izpisku ni bilo prepoznanih plač ali bančnih stroškov.")
		return
	}
	s.mu.Lock()
	s.ensureCategoryLocked("Prihodek", "income")
	s.ensureCategoryLocked("Bančne storitve", "expense")
	result := s.importCandidatesLocked(items)
	if result.Imported > 0 {
		if err := s.persistTransactionsLocked(); err != nil {
			s.mu.Unlock()
			writeError(w, http.StatusInternalServerError, "Uvoza ni bilo mogoče shraniti.")
			return
		}
	}
	s.mu.Unlock()
	if settings.Storage != storageServer {
		writeJSON(w, 200, result)
		return
	}
	path, err := archiveBankDocument("OTP", item)
	if err != nil {
		writeError(w, 500, "PDF-ja ni bilo mogoče shraniti v arhiv.")
		return
	}
	if err := s.recordBankDocument(item, "OTP", path); err != nil {
		writeError(w, 500, "Arhiva ni bilo mogoče shraniti.")
		return
	}
	writeJSON(w, 200, result)
}
