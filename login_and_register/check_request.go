package login_and_register

import (
	"fmt"
	emailverifier "github.com/AfterShip/email-verifier"
	"log"
	"regexp"
)

var verifier = emailverifier.NewVerifier()

func validEmail(email string) bool {
	ret, err := verifier.Verify(email)
	if err != nil {
		fmt.Println("verify email address failed, error is: ", err)
		return false
	}
	if !ret.Syntax.Valid {
		fmt.Println("email address syntax is invalid")
		return false
	}
	return ret.Syntax.Valid
}

func validRegex(username string) bool {
	regex := "^[a-zA-Z0-9_-]+$"
	res, err := regexp.MatchString(regex, username)
	if err != nil {
		log.Fatalln(err)
	}
	return res
}

// checkUser Checks if given argument is a valid username or email
func checkUser(username string) bool {
	if validEmail(username) || validRegex(username) {
		log.Println(username + " is valid")
		return true
	} else {
		log.Println(username + " is invalid")
		return false
	}
}
