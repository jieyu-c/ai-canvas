package utils

import (
	"crypto/md5"
	"fmt"
)

const salt = "canvas-LTpLdeA$%"

func Md5WithSalt(src string) string {
	hash := md5.New()
	hash.Write([]byte(fmt.Sprintf("%s%s", src, salt)))
	return fmt.Sprintf("%x", hash.Sum(nil))
}
