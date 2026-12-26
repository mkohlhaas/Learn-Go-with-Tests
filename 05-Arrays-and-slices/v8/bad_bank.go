package main

type Transaction struct {
	From   string
	To     string
	Amount float64
}

func NewTransaction(from, to Account, amount float64) Transaction {
	return Transaction{From: from.Name, To: to.Name, Amount: amount}
}

type Account struct {
	Name    string
	Balance float64
}

func NewBalanceFor(account Account, transactions []Transaction) Account {
	return Reduce(
		transactions,
		applyTransaction,
		account,
	)
}

func applyTransaction(a Account, transaction Transaction) Account {
	if transaction.From == a.Name {
		a.Balance -= transaction.Amount
	}
	if transaction.To == a.Name {
		a.Balance += transaction.Amount
	}
	return a
}
