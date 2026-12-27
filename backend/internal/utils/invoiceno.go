package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func NewInvoiceNo() string {
	return fmt.Sprintf("INV-%s-%03d", time.Now().Format("20060102150405"), rand.Intn(1000))
}
