package registry

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	contractA = "CCW67TSZV3SSS2HXMBQ5JFGCKJNXKZM7UQUWUZPUTHXSTZLEO7SJMI75" // USDC on mainnet
	contractB = "CAS3J7GYLGXMF6TDJBBYYSE3HQ6BBSMLNUQ34T6TZMYMW2EVH34XOWMA" // XLM on mainnet
	account   = "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN" // the USDC issuer
)

func good() Vault {
	return Vault{
		ID: "good", Name: "Good", Manager: "Someone", Contract: contractA, Reader: "upshift",
		Code:     strings.Repeat("a1", 32),
		Total:    "The contract adds it up.",
		Evidence: []Evidence{{Shows: "The code", Link: "https://example.com/code"}},
	}
}

func file(t *testing.T, v Vault) *fstest.MapFile {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: data}
}

func TestEveryListedVaultIsValid(t *testing.T) {
	if _, err := All(); err != nil {
		t.Error(err)
	}
}

func TestGoodEntryIsAccepted(t *testing.T) {
	got, err := Load(fstest.MapFS{"good.json": file(t, good())})
	if err != nil || len(got) != 1 || got[0].Contract != contractA {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestBadEntriesAreRefused(t *testing.T) {
	typo := strings.Replace(contractA, "SSS", "SST", 1)
	for name, c := range map[string]struct {
		change func(*Vault)
		want   string
	}{
		"mistyped address":     {func(v *Vault) { v.Contract = typo }, "wrong checksum"},
		"short address":        {func(v *Vault) { v.Contract = contractA[:55] }, "not a Stellar address"},
		"empty address":        {func(v *Vault) { v.Contract = "" }, "not a Stellar address"},
		"wallet, not a vault":  {func(v *Vault) { v.Contract = account }, "not a contract address"},
		"unknown reader":       {func(v *Vault) { v.Reader = "guess" }, "not one the checker knows"},
		"no code":              {func(v *Vault) { v.Code = "" }, "code hash"},
		"short code":           {func(v *Vault) { v.Code = v.Code[1:] }, "code hash"},
		"code in capitals":     {func(v *Vault) { v.Code = strings.ToUpper(v.Code) }, "code hash"},
		"no evidence":          {func(v *Vault) { v.Evidence = nil }, "evidence is needed"},
		"link is not https":    {func(v *Vault) { v.Evidence[0].Link = "http://example.com" }, "not an https link"},
		"link has no site":     {func(v *Vault) { v.Evidence[0].Link = "https://" }, "not an https link"},
		"evidence unexplained": {func(v *Vault) { v.Evidence[0].Shows = " " }, "shows is empty"},
		"no name":              {func(v *Vault) { v.Name = "" }, "name is empty"},
		"no manager":           {func(v *Vault) { v.Manager = "" }, "manager is empty"},
		"total unexplained":    {func(v *Vault) { v.Total = "" }, "total is empty"},
		"accusing total":       {func(v *Vault) { v.Total = "The money is Missing." }, `says "Missing"`},
		"mistyped token":       {func(v *Vault) { v.WalletTokens = []string{typo} }, "wrong checksum"},
		"same token twice":     {func(v *Vault) { v.WalletTokens = []string{contractB, contractB} }, "there twice"},
		"accusing evidence":    {func(v *Vault) { v.Evidence[0].Shows = "Proof of fraud" }, `says "fraud"`},
	} {
		t.Run(name, func(t *testing.T) {
			v := good()
			c.change(&v)
			_, err := Load(fstest.MapFS{"good.json": file(t, v)})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("want an error with %q, got %v", c.want, err)
			}
		})
	}
}

func TestBadIDsAreRefused(t *testing.T) {
	for _, id := range []string{"Good", "good vault", "good--vault", "-good", "good_vault"} {
		v := good()
		v.ID = id
		if _, err := Load(fstest.MapFS{id + ".json": file(t, v)}); err == nil {
			t.Errorf("id %q was accepted", id)
		}
	}
}

func TestIDMustMatchFileName(t *testing.T) {
	_, err := Load(fstest.MapFS{"other.json": file(t, good())})
	if err == nil || !strings.Contains(err.Error(), "does not match the file name") {
		t.Errorf("got %v", err)
	}
}

func TestSameContractTwiceIsRefused(t *testing.T) {
	again := good()
	again.ID = "again"
	_, err := Load(fstest.MapFS{"good.json": file(t, good()), "again.json": file(t, again)})
	if err == nil || !strings.Contains(err.Error(), "already listed in again.json") {
		t.Errorf("got %v", err)
	}
}

func TestUnknownFieldAndExtraTextAreRefused(t *testing.T) {
	entry := string(file(t, good()).Data)
	for name, data := range map[string]string{
		"unknown field": strings.Replace(entry, `{`, `{"rating": 5, `, 1),
		"second entry":  entry + entry,
		"not JSON":      "hello",
	} {
		if _, err := Load(fstest.MapFS{"good.json": {Data: []byte(data)}}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestEveryProblemIsReported(t *testing.T) {
	one, two := good(), good()
	one.ID, one.Reader = "one", "guess"
	two.ID, two.Contract, two.Manager = "two", contractB, ""
	_, err := Load(fstest.MapFS{"one.json": file(t, one), "two.json": file(t, two)})
	if err == nil || !strings.Contains(err.Error(), "one.json") || !strings.Contains(err.Error(), "two.json") {
		t.Errorf("want both files named, got %v", err)
	}
}

// A note about transfers names the day it was read, and links each thing it says.
func TestNotesOnTransfersAreChecked(t *testing.T) {
	note := func() *SentOn {
		return &SentOn{Read: "2026-12-31", Lines: []Evidence{{Shows: "Where it went", Link: "https://example.com/tx"}}}
	}
	v := good()
	v.SentOn = note()
	if got, err := Load(fstest.MapFS{"good.json": file(t, v)}); err != nil || got[0].SentOn == nil {
		t.Fatalf("a good note was refused: %v", err)
	}
	for want, change := range map[string]func(*SentOn){
		"the day it was read": func(n *SentOn) { n.Read = "31 December" },
		"at least one line":   func(n *SentOn) { n.Lines = nil },
		"not an https link":   func(n *SentOn) { n.Lines[0].Link = "" },
		"is empty":            func(n *SentOn) { n.Lines[0].Shows = " " },
		"the chain shows":     func(n *SentOn) { n.Lines[0].Shows = "The money is missing" },
	} {
		v.SentOn = note()
		change(v.SentOn)
		if _, err := Load(fstest.MapFS{"good.json": file(t, v)}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
}
