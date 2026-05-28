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

func getTenPosts() ([]models.PostData, error) {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts?_limit=10")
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users", "details": err.Error()})
		return
	}

	posts, err := getTenPosts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts", "details": err.Error()})
		return
	}

	userMap := make(map[int]models.UserInfo)
	for _, u := range users {
		userMap[u.ID] = u
	}

	response := make([]models.PostWithUser, 0, len(posts))
	for _, p := range posts {
		author, exists := userMap[p.UserID]
		if !exists {
			author = models.UserInfo{UserName: "unknown"}
		}

		postUser := models.PostWithUser{
			UserName: author.UserName,
			Body:     p.Body,
		}

		response = append(response, postUser)
	}

	ctx.JSON(http.StatusOK, response)
}
