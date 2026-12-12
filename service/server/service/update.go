package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/conf"
)

const githubReleasesURL = "https://api.github.com/repos/winezer0/v2rayA/releases?per_page=100"

type githubRelease struct {
	TagName    string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func CheckUpdate() (foundNew bool, remoteVersion string, err error) {
	client := &http.Client{Timeout: 10 * time.Second}
	return checkUpdate(client, githubReleasesURL, conf.Version)
}

func checkUpdate(client *http.Client, releasesURL, currentVersion string) (foundNew bool, remoteVersion string, err error) {
	req, err := http.NewRequest(http.MethodGet, releasesURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "v2rayA")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, "", fmt.Errorf("GitHub releases API returned %s", resp.Status)
	}
	var releases []githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&releases); err != nil {
		return false, "", fmt.Errorf("decode GitHub releases: %w", err)
	}

	allowPrerelease := strings.Contains(strings.TrimPrefix(currentVersion, "v"), "-")
	for _, release := range releases {
		if release.Draft || (release.Prerelease && !allowPrerelease) || release.TagName == "" {
			continue
		}
		if remoteVersion == "" {
			if _, err := common.VersionGreaterEqual(release.TagName, release.TagName); err == nil {
				remoteVersion = release.TagName
			}
			continue
		}
		newer, compareErr := common.VersionGreaterEqual(release.TagName, remoteVersion)
		if compareErr == nil && newer {
			remoteVersion = release.TagName
		}
	}
	if remoteVersion == "" {
		return false, "", fmt.Errorf("GitHub has no valid releases for this update channel")
	}
	currentIsNewer, err := common.VersionGreaterEqual(currentVersion, remoteVersion)
	return !currentIsNewer, remoteVersion, err
}
