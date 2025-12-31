package utils

import (
	"fmt"
	"time"
)

const Usercollection string = "Users"
const UsernameParam string = "username"


type JSONTime struct {
	timestamp []byte
}

func (jt *JSONTime) SetTime(t time.Time) {
	jt.timestamp = []byte(fmt.Sprintf("\"%s\"", time.Time(t).Format(time.DateTime)))
}
