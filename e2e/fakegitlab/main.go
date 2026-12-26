// Command fakegitlab answers the questions of MR Monitor with made-up merge
// requests, for the browser tests and for a look at the app without an account.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const viewer = "mint"

// object is a JSON object.
type object map[string]any

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:" + cmp.Or(os.Getenv("PORT"), "8081"),
		Handler:           http.HandlerFunc(answer),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func answer(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		answerREST(w, r)
		return
	}
	var asked struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	data := object{}
	switch {
	case strings.Contains(asked.Query, "commitsWithoutMergeCommits"):
		data["currentUser"] = object{"mergeRequests": page(withCommits(authored))}
	case strings.Contains(asked.Query, "state: merged"):
		data["currentUser"] = object{"username": viewer, "mergeRequests": page(merged())}
	case strings.Contains(asked.Query, "discussions("):
		data["mergeRequest"] = object{"discussions": page(threads[fmt.Sprint(asked.Variables["id"])])}
	case strings.Contains(asked.Query, "reviewRequestedMergeRequests"):
		data["currentUser"] = object{"username": viewer, "mergeRequests": page(toReview)}
	case strings.Contains(asked.Query, "project("):
		project := object{"mergeRequest": nil}
		for id, node := range lookups {
			if node["iid"] == asked.Variables["iid"] && node["project"].(object)["fullPath"] == asked.Variables["project"] {
				project["mergeRequest"] = object{"id": id}
			}
		}
		data["project"] = project
	case strings.Contains(asked.Query, "mergeRequest(id:"):
		for name, id := range asked.Variables {
			data["m"+strings.TrimPrefix(name, "id")] = lookups[fmt.Sprint(id)]
		}
	default:
		data["currentUser"] = object{"username": viewer, "mergeRequests": page(authored)}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(object{"data": data}); err != nil {
		log.Print(err)
	}
}

// answerREST knows the commits of a branch named beta, which the project shop/web
// does not have.
func answerREST(w http.ResponseWriter, r *http.Request) {
	path := r.URL.EscapedPath()
	var body any = []object{}
	switch {
	case strings.Contains(path, "/branches/"):
		http.Error(w, `{"message":"404 Branch Not Found"}`, http.StatusNotFound)
		return
	case strings.Contains(path, "shop%2Fapi") && r.URL.Query().Get("ref_name") == "beta":
		body = []object{
			commitOf(42, -2),
			commitOf(40, 2),
			{"author_email": "ton@example.com", "authored_date": started, "committed_date": started},
		}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Print(err)
	}
}

var started = time.Now().Truncate(time.Second)

// commitOf returns the commit of a merge request as the REST API does, some hours
// after its version in the merge request.
func commitOf(iid, hoursLater int) object {
	written := started.Add(-time.Duration(iid) * time.Hour)
	return object{
		"author_email":   viewer + "@example.com",
		"authored_date":  written,
		"committed_date": written.Add(time.Duration(hoursLater) * time.Hour),
	}
}

func withCommits(mergeRequests []object) []object {
	var nodes []object
	for _, node := range mergeRequests {
		var iid int
		if _, err := fmt.Sscan(node["iid"].(string), &iid); err != nil {
			log.Fatal(err)
		}
		commit := commitOf(iid, 0)
		nodes = append(nodes, object{
			"id":      node["id"],
			"project": node["project"],
			"commits": object{"nodes": []object{{
				"authorEmail":   commit["author_email"],
				"authoredDate":  commit["authored_date"],
				"committedDate": commit["committed_date"],
			}}},
		})
	}
	return nodes
}

func page(nodes []object) object {
	if nodes == nil {
		nodes = []object{}
	}
	return object{
		"pageInfo": object{"hasNextPage": false},
		"nodes":    nodes,
	}
}

// mergeRequest returns one that is ready to be merged, with some fields changed.
func mergeRequest(iid int, project, title string, hoursAgo int, changes object) object {
	openedAt := time.Now().Add(-time.Duration(hoursAgo) * time.Hour)
	node := object{
		"id":                         fmt.Sprintf("gid://gitlab/MergeRequest/%d", iid),
		"iid":                        fmt.Sprint(iid),
		"title":                      title,
		"webUrl":                     fmt.Sprintf("https://git.example.com/%s/-/merge_requests/%d", project, iid),
		"state":                      "opened",
		"createdAt":                  openedAt,
		"updatedAt":                  openedAt,
		"sourceBranch":               fmt.Sprintf("branch-%d", iid),
		"targetBranch":               "main",
		"diffHeadSha":                fmt.Sprintf("%040x", iid),
		"detailedMergeStatus":        "MERGEABLE",
		"resolvableDiscussionsCount": 0,
		"resolvedDiscussionsCount":   0,
		"project":                    object{"fullPath": project},
		"author":                     object{"username": viewer},
		"reviewers":                  object{"nodes": []object{reviewer("ton", "APPROVED")}},
		"approvedBy":                 object{"nodes": []object{{"username": "ton"}}},
	}
	for name, value := range changes {
		node[name] = value
	}
	return node
}

func reviewer(username, state string) object {
	return object{"username": username, "mergeRequestInteraction": object{"reviewState": state}}
}

var authored = []object{
	mergeRequest(42, "shop/api", "Export orders as a spreadsheet", 50, object{"conflicts": true, "detailedMergeStatus": "CONFLICT"}),
	mergeRequest(40, "shop/api", "Count stock in the time zone of the store", 30, object{"targetBranch": "branch-42"}),
	mergeRequest(18, "shop/web", "Let people search by barcode", 75, object{"headPipeline": object{"status": "FAILED"}}),
	mergeRequest(21, "platform/observability/collector", "Keep labels short enough for the limit of the metrics store when a team name is very long", 200, object{"resolvableDiscussionsCount": 1}),
	mergeRequest(43, "shop/api", "Send receipts from a queue", 4, object{"headPipeline": object{"status": "RUNNING"}, "detailedMergeStatus": "CI_STILL_RUNNING"}),
	mergeRequest(19, "shop/web", "Show prices with the tax of the region", 26, object{"approvedBy": object{"nodes": []object{}}, "reviewers": object{"nodes": []object{reviewer("fah", "UNREVIEWED")}}}),
	mergeRequest(44, "shop/api", "Try another cache", 100, object{"draft": true, "detailedMergeStatus": "DRAFT_STATUS"}),
}

var toReview = []object{
	mergeRequest(17, "shop/web", "Cache user lookups", 5, object{"author": object{"username": "ton"}, "reviewers": object{"nodes": []object{reviewer(viewer, "UNREVIEWED")}}}),
	mergeRequest(16, "shop/web", "Replace the date picker", 60, object{"author": object{"username": "fah"}, "reviewers": object{"nodes": []object{reviewer(viewer, "REVIEWED")}}, "resolvableDiscussionsCount": 1}),
}

// merged returns the merge requests of the last months, more of them lately. The
// weekends are quiet.
func merged() []object {
	titles := []string{
		"Fix the total of a refund",
		"Show when a store opens",
		"Read settings once",
		"Retry a payment that timed out",
		"Drop the old address form",
	}
	var nodes []object
	for daysAgo := range 170 {
		at := time.Now().AddDate(0, 0, -daysAgo).Add(-time.Hour)
		if at.Weekday() == time.Saturday || at.Weekday() == time.Sunday {
			continue
		}
		for i := range (daysAgo*7 + 3) % (5 - daysAgo/60) {
			iid := 1000 - daysAgo*4 - i
			hours := 3 + (iid*37)%60 + daysAgo/4
			if iid%17 == 0 {
				hours *= 5
			}
			nodes = append(nodes, mergeRequest(iid, "shop/api", titles[iid%len(titles)], hours+daysAgo*24+1, object{"state": "merged", "mergedAt": at}))
		}
	}
	return nodes
}

// lookups are merge requests that only a link leads to, by their ID.
var lookups = map[string]object{
	"gid://gitlab/MergeRequest/7": mergeRequest(7, "platform/gateway", "Limit requests of each client", 20, object{"author": object{"username": "fah"}}),
	"gid://gitlab/MergeRequest/8": mergeRequest(8, "platform/gateway", "Log slow answers", 90, object{"author": object{"username": "ton"}, "state": "merged"}),
}

// threads are the discussions of a merge request by its ID.
var threads = map[string][]object{
	"gid://gitlab/MergeRequest/21": {thread("ton", "ton")},
	"gid://gitlab/MergeRequest/16": {thread(viewer, "fah")},
}

func thread(startedBy, lastReplyBy string) object {
	note := func(username string) object {
		return object{"nodes": []object{{"author": object{"username": username}}}}
	}
	return object{
		"resolvable": true,
		"resolved":   false,
		"first":      note(startedBy),
		"last":       note(lastReplyBy),
	}
}
