package github

import (
	"io"
)

func GetContributorsInRepository(client *Client, repository string) ([]byte, error, int) {
	resp, err := client.httpClient.Get("https://api.github.com/repos/" + repository + "/contributors")

	if err != nil {
		return nil, err, resp.StatusCode
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err, resp.StatusCode
	}

	return body, nil, resp.StatusCode
}
