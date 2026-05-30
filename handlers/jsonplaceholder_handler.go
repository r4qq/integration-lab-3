package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"r4qq/external-api/models"

	"github.com/gin-gonic/gin"
)

func getUsers() ([]models.UserInfo, error) {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/users")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("users API returned status: %d", resp.StatusCode)
	}

	var users []models.UserInfo
	if err = json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return nil, err
	}

	return users, nil
}

func getPosts() ([]models.PostData, error) {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("posts API returned status: %d", resp.StatusCode)
	}

	var posts []models.PostData
	if err = json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPostsAndUsers(ctx *gin.Context) {
	users, err := getUsers()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	posts, err := getPosts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// mapa. klucz - userID, wartość - liczba postów
	postCount := make(map[int]int)
	for _, p := range posts {
		postCount[p.UserID]++
	}

	response := make([]models.UserPostCount, 0, len(posts))
	for _, u := range users {

		count := postCount[u.ID]

		userData := models.UserPostCount{
			UserName: u.UserName,
			Amount:   count,
		}

		response = append(response, userData)
	}

	ctx.JSON(http.StatusOK, response)
}
