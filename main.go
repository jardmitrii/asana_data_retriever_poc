package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

const (
	baseUrl      = "https://app.asana.com/api/1.0/"
	usersUrl     = baseUrl + "users"
	projectsUrl  = baseUrl + "projects"
	token        = "my_test_token"
	dirToSave    = "tmp"
	rateLimit    = 150 // per minute
	burstLimit   = 50  // simultaneous calls
	defaultDelay = time.Second
)

type CompactEntity struct {
	Gid          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name"`
}

type DataResp struct {
	Data []CompactEntity `json:"data"`
}

type httpClient struct {
	client       *http.Client
	rate         *rate.Limiter
	maxRetries   int
	delayRetries time.Duration
}

func (c *httpClient) Do(req *http.Request) ([]byte, error) {
	ctx := context.Background()
	err := c.rate.Wait(ctx)
	if err != nil {
		return nil, err
	}

	for attempts := 0; attempts < c.maxRetries; attempts++ {
		resp, err := c.client.Do(req)
		defer func() {
			if resp.Body != nil {
				err := resp.Body.Close()
				if err != nil {
					fmt.Println(err)
				}
			}
		}()

		if err != nil {
			if attempts == c.maxRetries {
				fmt.Printf("Fail after %d)\n", attempts)
				return nil, err
			}
			time.Sleep(c.delayRetries)
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			if attempts == c.maxRetries {
				fmt.Printf("Fail after %d)\n", attempts)
				return nil, err
			}

			retryAfter := resp.Header.Get("Retry-After")
			if retryAfter != "" {
				delay, err := strconv.Atoi(retryAfter)
				if err != nil {
					fmt.Println(err)
					time.Sleep(c.delayRetries)
				}
				time.Sleep(time.Duration(delay) * time.Second)
			}
			fmt.Println("Too many requests")
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}

		return body, nil
	}

	return nil, errors.New("max retries exceeded")
}

func main() {
	resp, err := makeRequest(usersUrl)
	if err != nil {
		fmt.Println(err)
		return
	}
	users := DataResp{}
	err = json.Unmarshal(resp, &users)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(users)
	path := filepath.Join(dirToSave, "users")
	err = saveDataIntoFiles(path, users)
	if err != nil {
		fmt.Println(err)
	}

	resp, err = makeRequest(projectsUrl)
	if err != nil {
		fmt.Println(err)
		return
	}
	projects := DataResp{}
	err = json.Unmarshal(resp, &projects)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(projects)

	path = filepath.Join(dirToSave, "projects")
	err = saveDataIntoFiles(path, projects)
	if err != nil {
		fmt.Println(err)
	}
}

func makeRequest(url string) ([]byte, error) {
	rec, _ := http.NewRequest("GET", url, nil)
	rec.Header.Add("Authorization", "Bearer "+token)
	rec.Header.Add("Content-Type", "application/json")
	rec.Header.Add("Accept", "application/json")

	limiter := rate.NewLimiter(rate.Limit(rateLimit/60), burstLimit)
	client := newHTTPClient(limiter, 3, defaultDelay)
	body, err := client.Do(rec)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return body, nil
}

func saveDataIntoFiles(path string, data DataResp) error {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		err := os.MkdirAll(path, os.ModePerm)
		if err != nil {
			fmt.Println(err)
			return err
		}
	}

	for _, project := range data.Data {
		fmt.Println(project)
		fileName := fmt.Sprintf("%s/%s_%s.json", path, project.Gid, strings.ReplaceAll(project.Name, " ", "_"))
		if err != nil {
			fmt.Println(err)
		}
		bytes, err := json.Marshal(data)
		if err != nil {
			fmt.Println(err)
			return err
		}
		err = os.WriteFile(fileName, bytes, 0644)
		if err != nil {
			fmt.Println(err)
			return err
		}
	}

	return nil
}

func newHTTPClient(limiter *rate.Limiter, maxRetries int, delay time.Duration) httpClient {
	delay = max(delay, defaultDelay)
	return httpClient{
		client:       http.DefaultClient,
		rate:         limiter,
		maxRetries:   maxRetries,
		delayRetries: delay,
	}
}
