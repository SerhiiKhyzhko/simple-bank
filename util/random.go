package util

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz"

func init() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

//Generates random intteger between min and max
func GetRandomInt(min, max int64) int64 {
	return min + rand.Int63n(max - min + 1)
}

//Generates random string of length l
func GetRandomString(l int) string {
	var sb strings.Builder
	k := len(alphabet) 
	for i := 0; i < l; i ++ {
		b := alphabet[rand.Intn(k)] 
		sb.WriteByte(b)
	} 

	return sb.String()
}

//Generates random owner name 
func RandomOwner(l int) string {
	return GetRandomString(l)
}

//Generates random balance 
func RandomBalance() int64 {
	return GetRandomInt(100, 1000)
}

//Generate rundom currency code 
func RandomCurrency() string {
	curencies := []string{"UAH", "EUR", "USD"}
	i := len(curencies)
	return curencies[rand.Intn(i)]
}

func RandomEmail() string {
	return fmt.Sprintf("%s@email.com", GetRandomString(6))
}
