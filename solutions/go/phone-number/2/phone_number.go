package phonenumber

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var ErrInvalidNumber = errors.New("invalid phone number")

func Number(phoneNumber string) (string, error) {
	number, _, _, _ := ParseNumber(phoneNumber)

	if number == "" {
		return "", ErrInvalidNumber
	}

	return number, nil
}

func AreaCode(phoneNumber string) (string, error) {
	number, areaCode, _, _ := ParseNumber(phoneNumber)

	if number == "" {
		return "", ErrInvalidNumber
	}

	return areaCode, nil
}

func Format(phoneNumber string) (string, error) {
	number, areaCode, exchangeCode, subscriberNumber := ParseNumber(phoneNumber)

	if number == "" {
		return "", ErrInvalidNumber
	}

	return fmt.Sprintf("(%s) %s-%s", areaCode, exchangeCode, subscriberNumber), nil
}

func ParseNumber(phoneNumber string) (validNumber, areaCode, exchangeCode, subscriberNumber string) {
	digitsRegexp := regexp.MustCompile("[0-9]+")
	digits := digitsRegexp.FindAllString(phoneNumber, -1)
	number := strings.Join(digits, "")

	if len(number) == 11 && number[0] == '1' {
		number = number[1:]
	}

	if len(number) == 10 {
		areaCode = number[0:3]
		exchangeCode = number[3:6]
		subscriberNumber = number[6:]

		if areaCode[:1] != "0" &&
			areaCode[:1] != "1" &&
			exchangeCode[:1] != "0" &&
			exchangeCode[:1] != "1" {
			validNumber = number
		}
	}

	return
}
