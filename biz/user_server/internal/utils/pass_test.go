package utils

import (
	"fmt"
	"testing"
)

func TestMd5Password(t *testing.T) {
	s := "123456"
	fmt.Println(Md5Password(s))
}
