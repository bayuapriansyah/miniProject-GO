package utils

import (
	"strconv"
)

func ParsePagination(pageStr, sizeStr string) (page, size int){
	page = 1
	size = 10
	
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr);
		err == nil && p > 0 { page = p }
	}
	if sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr);
		err == nil && s > 0 { size = s }
	}
	return
}