package helpers

import (
	"net/http"
	"strconv"
)

func ParsePath(r *http.Request, name string) (int, error) {
	return strconv.Atoi(r.PathValue(name))
}
