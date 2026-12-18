package checkout

import "example/payment"

const statusRefunded payment.Status = "refunded"

func Label(status payment.Status) string {
	// lint:exhaustive
	switch status {
	case payment.StatusPending:
		return "Pending"
	case payment.StatusSettled:
		return "Settled"
	case payment.StatusFailed:
		return "Failed"
	}

	return ""
}

func IsFinal(status payment.Status) bool {
	// lint:exhaustive
	switch status {
	case payment.StatusSettled:
		return true
	}

	return false
}

func IsRefunded(status payment.Status) bool {
	// lint:exhaustive
	switch status {
	case payment.StatusPending, payment.StatusSettled, payment.StatusFailed:
		return false
	case statusRefunded:
		return true
	}

	return false
}

func IsRefundedIncludingLocal(status payment.Status) bool {
	// lint:exhaustive -include-current-package
	switch status {
	case payment.StatusPending, payment.StatusSettled, payment.StatusFailed:
		return false
	case statusRefunded:
		return true
	}

	return false
}

func IsInstant(method payment.Method) bool {
	// lint:exhaustive
	switch method {
	case payment.MethodCard:
		return true
	case payment.MethodBankTransfer:
		return false
	}

	return false
}

func WithDefault(status payment.Status) bool {
	// lint:exhaustive
	switch status {
	case payment.StatusSettled:
		return true
	default:
		return false
	}
}

func UnknownOption(status payment.Status) bool {
	// lint:exhaustive include-vars
	switch status {
	case payment.StatusPending, payment.StatusSettled, payment.StatusFailed:
		return true
	}

	return false
}

func Detached(status payment.Status) bool {
	// lint:exhaustive

	switch status {
	case payment.StatusSettled:
		return true
	}

	return false
}

func Unsupported(amount float64) bool {
	// lint:exhaustive
	switch amount {
	case 0:
		return false
	}

	return true
}
