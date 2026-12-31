// Package registry is the public list of Stellar vaults that Countheld checks.
package registry

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

//go:embed vaults
var files embed.FS

// Vault is one entry in the list.
type Vault struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Manager  string     `json:"manager"`
	Contract string     `json:"contract"`
	Reader   string     `json:"reader"`   // how the checker reads this kind of contract
	Code     string     `json:"code"`     // hash of the code the contract ran when this entry was written
	Total    string     `json:"total"`    // where the reported total comes from, in plain words
	Evidence []Evidence `json:"evidence"` // links that back up Total

	// WalletTokens are the contracts of tokens to look for in the manager's wallets, besides the vault's own
	// asset. The network cannot list everything a wallet holds, so the checker has to know what to ask for.
	WalletTokens []string `json:"wallet_tokens,omitempty"`

	// SentOn says where the manager's wallets sent money, as far as public records showed on one day. It is for
	// readers: nothing is counted from it.
	SentOn *SentOn `json:"sent_on,omitempty"`
}

// SentOn is one reading of the records of the manager's wallets.
type SentOn struct {
	Read  string     `json:"read"`  // the day the records were read, as 2026-12-31
	Lines []Evidence `json:"lines"` // each thing they showed, with a link
}

// Evidence is one link and what a reader will find there.
type Evidence struct {
	Shows string `json:"shows"`
	Link  string `json:"link"`
}

// readers are the kinds of contract the checker knows how to read.
var readers = map[string]bool{
	"upshift":   true, // vaults running Upshift's Stellar vault code
	"untangled": true, // Untangled's curator vault
	"defa":      true, // the contract that adds up DeFa's loan pools
	"defindex":  true, // a DeFindex vault
}

var (
	idPattern   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	codePattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// We say what is not shown. We do not accuse anyone.
	accusing = regexp.MustCompile(`(?i)\b(missing|fake|fraud\w*|scam\w*|stolen|steal\w*|ponzi|lie[sd]?|lying)\b`)
)

// All returns every vault in the list, in order of ID.
func All() ([]Vault, error) {
	dir, err := fs.Sub(files, "vaults")
	if err != nil {
		return nil, err
	}
	return Load(dir)
}

// Load reads every entry in dir and checks it. It reports all the problems it finds, not only the first.
func Load(dir fs.FS) ([]Vault, error) {
	names, err := fs.Glob(dir, "*.json")
	if err != nil {
		return nil, err
	}
	var vaults []Vault
	var problems []error
	listed := map[string]string{} // contract -> file it is already in
	for _, name := range names {
		v, err := read(dir, name)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if first, ok := listed[v.Contract]; ok {
			problems = append(problems, fmt.Errorf("%s: contract is already listed in %s", name, first))
			continue
		}
		listed[v.Contract] = name
		vaults = append(vaults, v)
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return vaults, nil
}

func read(dir fs.FS, name string) (Vault, error) {
	data, err := fs.ReadFile(dir, name)
	if err != nil {
		return Vault{}, err
	}
	var v Vault
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // a misspelled field must not pass quietly
	if err := dec.Decode(&v); err != nil {
		return Vault{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return Vault{}, errors.New("has something after the entry")
	}
	if v.ID != strings.TrimSuffix(path.Base(name), ".json") {
		return Vault{}, fmt.Errorf("id %q does not match the file name", v.ID)
	}
	return v, v.check()
}

// check reports everything wrong with an entry.
func (v Vault) check() error {
	var problems []error
	add := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	if !idPattern.MatchString(v.ID) {
		add("id %q must be small letters, numbers and single dashes", v.ID)
	}
	text := map[string]string{"name": v.Name, "manager": v.Manager, "total": v.Total}
	if err := checkContractAddress(v.Contract); err != nil {
		add("contract %w", err)
	}
	if !readers[v.Reader] {
		add("reader %q is not one the checker knows", v.Reader)
	}
	if !codePattern.MatchString(v.Code) {
		add("code %q must be the contract's code hash: 64 of 0-9 and a-f", v.Code)
	}
	if len(v.Evidence) == 0 {
		add("evidence is needed: add at least one link")
	}
	links := func(kind string, list []Evidence) {
		for i, e := range list {
			text[fmt.Sprintf("%s %d shows", kind, i+1)] = e.Shows
			if u, err := url.Parse(e.Link); err != nil || u.Scheme != "https" || u.Host == "" {
				add("%s %d: %q is not an https link", kind, i+1, e.Link)
			}
		}
	}
	links("evidence", v.Evidence)
	if n := v.SentOn; n != nil {
		if _, err := time.Parse(time.DateOnly, n.Read); err != nil {
			add("sent_on read %q must be the day it was read, as 2026-12-31", n.Read)
		}
		if len(n.Lines) == 0 {
			add("sent_on needs at least one line")
		}
		links("sent_on line", n.Lines)
	}
	asked := map[string]bool{}
	for _, token := range v.WalletTokens {
		if err := checkContractAddress(token); err != nil {
			add("wallet token %q %w", token, err)
		}
		if asked[token] {
			add("wallet token %s is there twice", token)
		}
		asked[token] = true
	}
	for field, s := range text {
		if strings.TrimSpace(s) == "" {
			add("%s is empty", field)
		}
		if word := accusing.FindString(s); word != "" {
			add("%s says %q: write what the chain shows instead", field, word)
		}
	}
	return errors.Join(problems...)
}
