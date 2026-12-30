package main

import "io"

// ParseGreenhouse is step 6a. It reads the JSON from
// https://boards-api.greenhouse.io/v1/boards/{company}/jobs
// and returns its jobs for the given sponsor.
// PostedOn comes from "first_published": convert it to UTC, then keep only the day.
func ParseGreenhouse(body io.Reader, sponsor Sponsor) ([]Job, error) {
	return nil, errNotSolved
}

// ParseRecruitee is step 6b. It reads the JSON from
// https://{company}.recruitee.com/api/offers/
// and returns its jobs for the given sponsor.
// PostedOn comes from "published_at": keep only the day.
func ParseRecruitee(body io.Reader, sponsor Sponsor) ([]Job, error) {
	return nil, errNotSolved
}
