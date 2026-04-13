package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"frontend/src/requests"
	"net/http"
	"time"
)

type User struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Nick     string `json:"nick"`
	Password string `json:"password"`
}

type UserResponse struct {
	Id        uint64         `json:"id"`
	Name      string         `json:"name"`
	Nick      string         `json:"nick"`
	Email     string         `json:"email"`
	CreatedAt time.Time      `json:"created_at"`
	Followers []UserResponse `json:"followers,omitempty"`
	Following []UserResponse `json:"following,omitempty"`
	Posts     []Post         `json:"posts,omitempty"`
}

func GetAllUserData(userId uint64, r *http.Request) (UserResponse, error) {
	channUser := make(chan UserResponse)
	channFollowers := make(chan []UserResponse)
	channFollowing := make(chan []UserResponse)
	channPosts := make(chan []Post)

	go GetUserData(channUser, userId, r)
	go GetFollowers(channFollowers, userId, r)
	go GetFollowing(channFollowing, userId, r)
	go GetPosts(channPosts, userId, r)

	var (
		user      UserResponse
		followers []UserResponse
		following []UserResponse
		posts     []Post
	)

	for range 4 {
		select {
		case loadedUser := <-channUser:
			if loadedUser.Id == 0 {
				return UserResponse{}, errors.New("Failed to load user data")
			}

			user = loadedUser
		case loadedFollowers := <-channFollowers:
			if loadedFollowers == nil {
				return UserResponse{}, errors.New("Failed to load followers data")
			}

			followers = loadedFollowers
		case loadedFollowing := <-channFollowing:
			if loadedFollowing == nil {
				return UserResponse{}, errors.New("Failed to load following data")
			}

			following = loadedFollowing
		case loadedPosts := <-channPosts:
			if loadedPosts == nil {
				return UserResponse{}, errors.New("Failed to load posts data")
			}

			posts = loadedPosts
		}
	}

	user.Followers = followers
	user.Following = following
	user.Posts = posts

	return user, nil
}

func GetUserData(chann chan<- UserResponse, userId uint64, r *http.Request) {
	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/users/%d", userId), nil)
	if err != nil {
		chann <- UserResponse{}
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		chann <- UserResponse{}
		return
	}

	var user UserResponse
	if err = json.NewDecoder(res.Body).Decode(&user); err != nil {
		chann <- UserResponse{}
		return
	}

	chann <- user
}

func GetFollowers(chann chan<- []UserResponse, userId uint64, r *http.Request) {
	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/users/%d/followers", userId), nil)
	if err != nil {
		chann <- nil
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		chann <- nil
		return
	}

	var followers []UserResponse
	if err = json.NewDecoder(res.Body).Decode(&followers); err != nil {
		chann <- nil
		return
	}

	if followers == nil {
		chann <- make([]UserResponse, 0)
		return
	}

	chann <- followers
}

func GetFollowing(chann chan<- []UserResponse, userId uint64, r *http.Request) {
	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/users/%d/following", userId), nil)
	if err != nil {
		chann <- nil
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		chann <- nil
		return
	}

	var following []UserResponse
	if err = json.NewDecoder(res.Body).Decode(&following); err != nil {
		chann <- nil
		return
	}

	if following == nil {
		chann <- make([]UserResponse, 0)
		return
	}

	chann <- following
}

func GetPosts(chann chan<- []Post, userId uint64, r *http.Request) {
	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/posts/user/%d", userId), nil)
	if err != nil {
		chann <- nil
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		chann <- nil
		return
	}

	var posts []Post
	if err = json.NewDecoder(res.Body).Decode(&posts); err != nil {
		chann <- nil
		return
	}

	if posts == nil {
		chann <- make([]Post, 0)
		return
	}

	chann <- posts
}
