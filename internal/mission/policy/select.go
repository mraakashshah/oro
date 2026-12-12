package policy

import "slices"

func choose(profiles []Profile, role string, eligible func(Profile) bool) (Profile, bool) {
	var best Profile
	for _, p := range profiles {
		if !slices.Contains(p.Roles, role) || !eligible(p) {
			continue
		}
		if best.ID == "" || p.Rank > best.Rank || (p.Rank == best.Rank && p.ID < best.ID) {
			best = p
		}
	}
	return best, best.ID != ""
}

func chooseAuthor(profiles []Profile) (Profile, bool) {
	return choose(profiles, "implement", func(Profile) bool { return true })
}

// Select fixes the best author before considering independent reviewers.
func Select(profiles []Profile, risk string) Route {
	author, ok := chooseAuthor(profiles)
	if !ok {
		return Route{Reason: "no_implementer"}
	}
	reviewer, ok := choose(profiles, "review", func(p Profile) bool {
		return p.ID != author.ID && (risk != "high" || p.Family != author.Family)
	})
	if !ok {
		return Route{Author: author.ID, Reason: "no_reviewer"}
	}
	return Route{Author: author.ID, Reviewer: reviewer.ID}
}
