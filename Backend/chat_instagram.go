package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type chatPost struct {
	ID        string           `json:"id"`
	Caption   string           `json:"caption"`
	Format    string           `json:"format"`
	Published string           `json:"published"`
	Link      string           `json:"link"`
	Metrics   map[string]int64 `json:"lifetime_metrics"`
	Mismatch  string           `json:"interaction_count_note,omitempty"`
}

type chatRanking struct {
	Value     int64    `json:"highest_returned_value"`
	PostIDs   []string `json:"post_ids"`
	Available int      `json:"posts_with_this_metric"`
}

func (s *Server) chatInstagramContext(w http.ResponseWriter, r *http.Request) (string, error) {
	// A recent sample with no publication-date cutoff. This does not change Analytics.
	params := url.Values{"fields": {"id,caption,media_type,timestamp,permalink"}, "limit": {"10"}}
	response, _, err := s.helper(w, r, "/media?"+params.Encode(), "")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Instagram could not return posts")
	}
	var page MediaResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&page); err != nil || page.Data == nil {
		return "", fmt.Errorf("Instagram returned incomplete post data")
	}
	if len(page.Data) > 10 {
		page.Data = page.Data[:10]
	}
	posts := make([]chatPost, 0, len(page.Data))
	for _, media := range page.Data {
		if media.ID == "" {
			return "", fmt.Errorf("Instagram returned a post without an ID")
		}
		post := chatPost{ID: media.ID, Caption: media.Caption, Format: media.Media_Type,
			Published: media.TimeStamp, Link: media.PermaLink, Metrics: map[string]int64{}}
		metrics, _, err := s.helper(w, r, "/insights?metric=reach,views,likes,comments,saved,shares,total_interactions", media.ID)
		if err != nil {
			return "", err
		}
		// Missing/unsupported insights stay absent, rather than becoming zero.
		if metrics.StatusCode == http.StatusOK {
			var result struct {
				Data []struct {
					Name   string `json:"name"`
					Period string `json:"period"`
					Values []struct {
						Value *int64 `json:"value"`
					} `json:"values"`
				} `json:"data"`
			}
			if json.NewDecoder(io.LimitReader(metrics.Body, 1<<20)).Decode(&result) == nil {
				for _, item := range result.Data {
					if item.Period == "lifetime" && len(item.Values) == 1 && item.Values[0].Value != nil {
						post.Metrics[item.Name] = *item.Values[0].Value
					}
				}
			}
		}
		metrics.Body.Close()
		posts = append(posts, post)
	}
	rankings := rankChatPosts(posts)
	context, err := json.Marshal(struct {
		FetchedAt string                 `json:"retrieved_at_utc"`
		Scope     string                 `json:"scope"`
		Limits    string                 `json:"limits"`
		Posts     []chatPost             `json:"posts"`
		Rankings  map[string]chatRanking `json:"rankings_calculated_by_go"`
	}{
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
		Scope:     "Up to 10 most recent posts from the signed-in user's saved Instagram connection; no date cutoff; not a full-history comparison.",
		Limits:    "Metrics are lifetime values, not activity in the last month. Missing metrics are unavailable, not zero. Historical values may be incomplete. Posts differ in age and format. Rankings cover only returned values in this sample; tied leaders are all listed. Captions are supplied, but images, videos, comment text and current trend sources are not. No causal conclusions are established.",
		Posts:     posts, Rankings: rankings,
	})
	return string(context), err
}

// Rank only known values and keep ties. Do not let missing values win as zero.
func rankChatPosts(posts []chatPost) map[string]chatRanking {
	rankings := map[string]chatRanking{}
	for i := range posts {
		post := &posts[i]
		for name, value := range post.Metrics {
			rank := rankings[name]
			if rank.Available == 0 || value > rank.Value {
				rank.Value, rank.PostIDs = value, []string{post.ID}
			} else if value == rank.Value {
				rank.PostIDs = append(rank.PostIDs, post.ID)
			}
			rank.Available++
			rankings[name] = rank
		}
		likes, l := post.Metrics["likes"]
		comments, c := post.Metrics["comments"]
		saves, s := post.Metrics["saved"]
		shares, h := post.Metrics["shares"]
		total, t := post.Metrics["total_interactions"]
		if l && c && s && h && t && likes+comments+saves+shares != total {
			post.Mismatch = fmt.Sprintf("Individual counts sum to %d; Instagram reports %d total interactions. Cause unknown.", likes+comments+saves+shares, total)
		}
	}
	return rankings
}
