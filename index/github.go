package index

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/google/go-github/v31/github"
	"github.com/srevinsaju/zap/config"
	"github.com/srevinsaju/zap/internal/helpers"
	"github.com/srevinsaju/zap/types"
)

func getRelease(releases []*github.RepositoryRelease, tag string) *github.RepositoryRelease {
	for i := range releases {
		if *releases[i].TagName == tag {
			return releases[i]
		}
	}
	return nil
}

func getAsset(assets []*github.ReleaseAsset, name string) *github.ReleaseAsset {
	for i := range assets {
		if *assets[i].Name == name {
			return assets[i]
		}
	}
	return nil
}

func filterGitHubReleasesByChannel(releases []*github.RepositoryRelease, channel string) []*github.RepositoryRelease {
	if channel == config.ChannelAny {
		return releases
	}

	var matching, others []*github.RepositoryRelease
	for _, release := range releases {
		if release == nil {
			continue
		}
		if (channel == config.ChannelStable && !release.GetPrerelease()) ||
			(channel == config.ChannelBeta && release.GetPrerelease()) {
			matching = append(matching, release)
		} else {
			others = append(others, release)
		}
	}

	if len(matching) > 0 {
		return matching
	}
	// If no release exists for the requested channel, fall back to the
	// remaining releases rather than failing the installation/upgrade.
	return others
}

func GitHubSurveyUserReleases(options types.InstallOptions, cfg config.Store) (types.ZapDlAsset, error) {
	var asset types.ZapDlAsset

	channel, err := config.ResolveChannel(options.Channel, cfg.Channel)
	if err != nil {
		return asset, err
	}

	logger.Debugf("Creating github client")
	client := github.NewClient(nil)

	slugProcessed := strings.Split(options.From, "/")

	owner, repo := slugProcessed[len(slugProcessed)-2], slugProcessed[len(slugProcessed)-1]
	logger.Debugf("Fetching releases from %s/%s", owner, repo)

	releases, _, err := client.Repositories.ListReleases(context.Background(), owner, repo, &github.ListOptions{})
	if err != nil {
		return asset, err
	}

	releases = filterGitHubReleasesByChannel(releases, channel)

	var tags []string
	for k := range releases {
		tags = append(tags, *releases[k].TagName)
	}
	if tags == nil {
		return types.ZapDlAsset{}, errors.New("no-release")
	}

	releaseUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "release",
		Array:      tags,
		Default:    tags[0],
		Options:    options,
	})
	if err != nil {
		return types.ZapDlAsset{}, err
	}

	release := getRelease(releases, releaseUserResponse)
	if release == nil {
		return types.ZapDlAsset{}, errors.New("invalid-asset-selected")
	}

	var assets []string
	for i := range release.Assets {
		if strings.HasSuffix(*release.Assets[i].Name, ".AppImage") || strings.HasSuffix(*release.Assets[i].Name, ".appimage") {
			assets = append(assets, *release.Assets[i].Name)
		}
	}

	assetsUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "asset",
		Array:      assets,
		Default:    assets[0],
		Options:    options,
	})
	if err != nil {
		return types.ZapDlAsset{}, err
	}

	// get the asset from the map, based on the filename
	assetGitHub := getAsset(release.Assets, assetsUserResponse)
	if assetGitHub == nil {
		return types.ZapDlAsset{}, err
	}

	return types.ZapDlAsset{
		Name:     *assetGitHub.Name,
		Download: *assetGitHub.BrowserDownloadURL,
		Size:     strconv.Itoa(*assetGitHub.Size/1_000_000) + " MB",
	}, err

}
