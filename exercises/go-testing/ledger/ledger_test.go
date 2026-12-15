package ledger

import "testing"

func setupLedger(t *testing.T) *Ledger {
	t.Helper()

	l := NewLedger()

	if err := l.CreateAccount("Alice"); err != nil {
		t.Fatal(err)
	}

	if err := l.Deposit("Alice", 1000); err != nil {
		t.Fatal(err)
	}

	return l
}

func TestDeposit(t *testing.T) {
	l := setupLedger(t)

	balance, exists := l.GetBalance("Alice")

	if !exists {
		t.Fatal("account does not exist")
	}

	if balance != 1000 {
		t.Error("expected balance 1000, got", balance)
	}
}

func TestWithdraw(t *testing.T) {
	// Arrange
	l := setupLedger(t)

	// Act
	err := l.Withdraw("Alice", 300)

	// Assert
	if err != nil {
		t.Fatalf("expected withdrawal to succeed, got: %v", err)
	}

	balance, exists := l.GetBalance("Alice")
	if !exists {
		t.Fatal("account does not exist")
	}
	if balance != 700 {
		t.Errorf("expected balance 700, got %d", balance)
	}
}

func TestInsufficientBalance(t *testing.T) {
	// Arrange
	l := setupLedger(t)

	// Act
	err := l.Withdraw("Alice", 1500)

	// Assert
	if err == nil {
		t.Fatal("expected withdrawal to fail for insufficient balance")
	}

	balance, exists := l.GetBalance("Alice")
	if !exists {
		t.Fatal("account does not exist")
	}
	if balance != 1000 {
		t.Errorf("expected balance to remain 1000, got %d", balance)
	}
}

func TestDuplicateAccount(t *testing.T) {
	// Arrange
	l := setupLedger(t)

	// Act
	err := l.CreateAccount("Alice")

	// Assert
	if err == nil {
		t.Fatal("expected duplicate account creation to fail")
	}

	balance, exists := l.GetBalance("Alice")
	if !exists {
		t.Fatal("account does not exist")
	}
	if balance != 1000 {
		t.Errorf("expected balance to remain 1000, got %d", balance)
	}
}

func TestWithdrawCases(t *testing.T) {
	type withdrawTestCase struct {
		name        string
		amount      int64
		wantBalance int64
		wantErr     bool
	}

	tests := []withdrawTestCase{
		{"normal withdrawal", 300, 700, false},
		{"exact balance", 1000, 0, false},
		{"insufficient balance", 1500, 1000, true},
		{"zero amount", 0, 1000, true},
		{"negative amount", -200, 1000, true},
		{"minimum positive amount", 1, 999, false},
		{"just below maximum", 999, 1, false},
		{"just above maximum", 1001, 1000, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			// Arrange
			l := setupLedger(t)

			// Act
			err := l.Withdraw("Alice", tc.amount)

			// Assert error
			if (err != nil) != tc.wantErr {
				t.Error("unexpected error result:", err)
			}

			// Assert balance
			balance, exists := l.GetBalance("Alice")

			if !exists {
				t.Fatal("account missing")
			}

			if balance != tc.wantBalance {
				t.Error("expected", tc.wantBalance, "got", balance)
			}
		})
	}
}
