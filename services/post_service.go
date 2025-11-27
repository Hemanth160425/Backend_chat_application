package services

import (
	"encoding/json"
	"time"

	"example.com/first-server/cache"
	"example.com/first-server/repository"
)



func CreatePost(userEmail, content string) (repository.Post, error) {
	return repository.CreatePost(userEmail, content)
}

func ListAllPosts() ([]repository.Post, error) {
	return repository.ListAllPosts()
}

func ListMyPosts(email string) ([]repository.Post, error) {
	return repository.ListPostsByUser(email)
}

// GetPosts is used by handlers; it returns posts for the given user with Redis caching
func GetPosts(email string) ([]repository.Post, error) {
	cacheKey := "posts:" + email

	// 1. Try Redis cache
	cached, err := cache.Rdb.Get(cache.Ctx, cacheKey).Result()
	if err == nil {
		var posts []repository.Post
		if jsonErr := json.Unmarshal([]byte(cached), &posts); jsonErr == nil {
			// cache hit and JSON ok
			return posts, nil
		}
	}

	// 2. Cache miss or unmarshal error → go to DB
	posts, err := ListMyPosts(email)
	if err != nil {
		return nil, err
	}

	// 3. Save to cache (5 min) - ignore marshal/set errors
	if data, mErr := json.Marshal(posts); mErr == nil {
		_ = cache.Rdb.Set(cache.Ctx, cacheKey, data, 5*time.Minute).Err()
	}

	return posts, nil
}

// UpdatePost updates a post by id; service returns only error
func UpdatePost(id int, content string) error {
	return repository.UpdatePostByID(id, content)
}

// DeletePost is used by handlers; signature (userEmail, id)
func DeletePost(userEmail string, id int) error {
	return repository.DeletePostByID(id, userEmail)
}
