package main

import (
	"fmt"
	"net/url"

	"github.com/your-project/pagination"
)

func main() {
	paginationHelper := pagination.NewPaginationHelper()

	options1 := pagination.RequestOptions{
		QueryParams: url.Values{"page": {"1"}, "size": {"10"}},
		PageSize:    10,
		PageNumber:  1,
	}

	options2 := pagination.RequestOptions{
		QueryParams: url.Values{"page": {"2"}, "size": {"10"}},
		PageSize:    10,
		PageNumber:  2,
	}

	resp1, err := paginationHelper.FetchPage(options1)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp1.Body.Close()

	if pagination.HasRequestOptionsChanged(options1, options2) {
		fmt.Println("Request options have changed")
		resp2, err := paginationHelper.FetchPage(options2)
		if err != nil {
			fmt.Println(err)
			return
		}
		defer resp2.Body.Close()
	} else {
		fmt.Println("Request options have not changed")
	}
}
