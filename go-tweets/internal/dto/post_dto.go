package dto

import "fmt"

type (
	CreatePostRequest struct {
		Title   string `json: "title" validate:"reqiured"`
		Content string `json: "content" validate:"required"`
	}

	CreatePostResponse struct {
		ID int64 `json: "id"`
	}
)

func doSome(things unit) {
	fmt.Println("do somthing")
}
