package main

import (
	"errors"
)

var Balance float64 = 0

func BolNul(amount float64) bool {
	if amount <= 0 {
		return false
	}
	return true
}

func topUpBalance(amount float64) error {
	if BolNul(amount) == false {
		return (errors.New("amount is incorrect"))
	} else {
		Balance = Balance + amount
	}
	return nil
}

func chargeFromBalance(amount float64) error {
	if BolNul(amount) == false {
		return (errors.New("amount is incorrect"))
	} else {
		Balance = Balance - amount
	}
	return nil
}

func TopUpAndGetBalance(amount float64) (float64, error) {
	if BolNul(amount) == false {
		Balance := 0
		return float64(Balance), (errors.New("amount is incorrect"))
	} else {
		Balance = Balance + amount
        if Balance < 0 {
            Balance := 0
            return float64(Balance), (errors.New("balance is incorrect"))
        }
		return Balance, nil
	}
}

func ChargeFromAndGetBalance(amount float64) (float64, error) {
	if BolNul(amount) == false {
		Balance := 0
		return float64(Balance), (errors.New("amount is incorrect"))
	} else {
		Balance = Balance - amount
        if Balance < 0 {
            Balance := 0
            return float64(Balance), (errors.New("balance is incorrect"))
        }
		return Balance, nil
	}
}

