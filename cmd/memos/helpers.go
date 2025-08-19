/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package memos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/ktr0731/go-fuzzyfinder"
	"github.com/spf13/viper"
)

type MemoListResponse struct {
	Memos []MemoResponse `json:"memos"`
}

type MemoResponse struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}
type MemoUpdateRequest struct {
	Content string `json:"content"`
}
type NewMemoRequest struct {
	Content    string `json:"content"`
	Visibility string `json:"visibility"`
}

func selectMemo() (*MemoResponse, string, string) {
	host := viper.GetString("host")
	token := viper.GetString("token")
	if host == "" || token == "" {
		fmt.Println("❌ Configuration not found. Please run 'okada login' first.")
		return nil, "", ""
	}

	memos, err := listMemos(host, token)
	if err != nil {
		fmt.Println("❌ Error fetching memos:", err)
		return nil, host, token
	}
	if len(memos) == 0 {
		fmt.Println("🤷 No memos found.")
		return nil, host, token
	}

	selectedMemo, err := selectMemoWithFuzzyFinder(memos)
	if err != nil {
		fmt.Println("👋 Operation cancelled.")
		return nil, host, token
	}
	return selectedMemo, host, token
}

func getContentFromEditor(initialContent string) (content string, saved bool, err error) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim"
	}
	tempFile, err := os.CreateTemp("", "memos-cli-*.md")
	if err != nil {
		return "", false, fmt.Errorf("could not create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())

	if initialContent != "" {
		if _, err := tempFile.Write([]byte(initialContent)); err != nil {
			return "", false, fmt.Errorf("could not write initial content: %w", err)
		}
	}
	// We must close the file to ensure the initial modification time is set correctly.
	if err := tempFile.Close(); err != nil {
		return "", false, fmt.Errorf("could not close temp file: %w", err)
	}

	initialStat, err := os.Stat(tempFile.Name())
	if err != nil {
		return "", false, fmt.Errorf("could not stat temp file: %w", err)
	}
	initialModTime := initialStat.ModTime()

	editorPath, err := exec.LookPath(editor)
	if err != nil {
		return "", false, fmt.Errorf("could not find editor '%s' in PATH: %w", editor, err)
	}

	cmd := exec.Command(editorPath, tempFile.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", false, fmt.Errorf("error opening editor: %w", err)
	}

	// Get the final modification time and compare it.
	finalStat, err := os.Stat(tempFile.Name())
	if err != nil {
		return "", false, fmt.Errorf("could not stat temp file after edit: %w", err)
	}

	// A save operation (:w, :wq, :x) will update the file's modification time.
	// A quit without saving (:q!) will not.
	wasSaved := finalStat.ModTime().After(initialModTime)

	fileContent, err := os.ReadFile(tempFile.Name())
	if err != nil {
		return "", false, fmt.Errorf("could not read temp file: %w", err)
	}

	return string(fileContent), wasSaved, nil
}

func createMemo(host, token, content, visibility string) error {
	url := fmt.Sprintf("%s/api/v1/memos", strings.TrimSuffix(host, "/"))
	payload := NewMemoRequest{
		Content:    content,
		Visibility: visibility,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("API returned non-200 status: %s\nResponse: %s", res.Status, string(body))
	}
	return nil
}

func selectMemoWithFuzzyFinder(memos []MemoResponse) (*MemoResponse, error) {
	idx, err := fuzzyfinder.Find(
		memos,
		func(i int) string {
			return fmt.Sprintf("%s | %s", memos[i].Name, strings.Split(memos[i].Content, "\n")[0])
		},
		fuzzyfinder.WithPreviewWindow(func(i, w, h int) string {
			if i == -1 {
				return ""
			}
			return memos[i].Content
		}),
	)
	if err != nil {
		return nil, err
	}
	return &memos[idx], nil
}

func listMemos(host, token string) ([]MemoResponse, error) {
	url := fmt.Sprintf("%s/api/v1/memos", strings.TrimSuffix(host, "/"))
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("API error: %s | %s", res.Status, string(body))
	}
	var listResp MemoListResponse
	if err := json.NewDecoder(res.Body).Decode(&listResp); err != nil {
		return nil, err
	}
	return listResp.Memos, nil
}

func updateMemo(host, token, memoName, content string) error {
	url := fmt.Sprintf("%s/api/v1/%s", strings.TrimSuffix(host, "/"), memoName)
	payload := MemoUpdateRequest{Content: content}
	jsonPayload, _ := json.Marshal(payload)
	req, _ := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("API error: %s | %s", res.Status, string(body))
	}
	return nil
}

func deleteMemo(host, token, memoName string) error {
	url := fmt.Sprintf("%s/api/v1/%s", strings.TrimSuffix(host, "/"), memoName)
	req, _ := http.NewRequest("DELETE", url, nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("API error: %s | %s", res.Status, string(body))
	}
	return nil
}
