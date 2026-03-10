package main

import "fmt"

// Vault is a double-entry bookkeeping service.
// Every transaction is a journal entry that debits one account and
// credits another by the same amount. This keeps the books balanced:
// total debits always equal total credits.
type Vault struct {
	accounts map[string]*Account
	journal  *Journal
}

func NewVault() *Vault {
	return &Vault{
		accounts: make(map[string]*Account),
		journal:  NewJournal(),
	}
}

func (v *Vault) CreateAccount(name, kind string) (*Account, error) {
	if _, ok := v.accounts[name]; ok {
		return nil, fmt.Errorf("account %q already exists", name)
	}
	acct := NewAccount(name, kind)
	v.accounts[name] = acct
	return acct, nil
}

func (v *Vault) GetAccount(name string) (*Account, error) {
	a, ok := v.accounts[name]
	if !ok {
		return nil, fmt.Errorf("account %q not found", name)
	}
	return a, nil
}

func (v *Vault) Accounts() []*Account {
	result := make([]*Account, 0, len(v.accounts))
	for _, a := range v.accounts {
		result = append(result, a)
	}
	return result
}

// Post creates a journal entry debiting one account and crediting another.
func (v *Vault) Post(debitName, creditName string, amount int, memo string) (*Entry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	debitAcct, ok := v.accounts[debitName]
	if !ok {
		return nil, fmt.Errorf("account %q not found", debitName)
	}
	creditAcct, ok := v.accounts[creditName]
	if !ok {
		return nil, fmt.Errorf("account %q not found", creditName)
	}
	entry := NewEntry(debitAcct, creditAcct, amount, memo)
	v.journal.Record(entry)
	return entry, nil
}

func (v *Vault) JournalEntries() []*Entry {
	return v.journal.Entries()
}

// TrialBalance returns total debits and total credits across all entries.
func (v *Vault) TrialBalance() (int, int) {
	totalDebits := 0
	totalCredits := 0
	for _, e := range v.journal.Entries() {
		totalDebits += e.Amount()
		totalCredits += e.Amount()
	}
	return totalDebits, totalCredits
}
