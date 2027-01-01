package vacancy

import "errors"

var ErrUnknownType = errors.New("this is not a type of role")

var typeNames = map[string]RoleType{
	"software": Software, "related": NearSoftware, "automation": PLCScada, "data": Data, "platform": FrontendDevOps, "embedded": Embedded,
}

// CheckType accepts an empty name, which stands for all types.
func CheckType(name string) error {
	if _, known := typeNames[name]; !known && name != "" {
		return ErrUnknownType
	}
	return nil
}

func OfType(jobs []Job, name string) []Job {
	if name == "" {
		return jobs
	}
	var found []Job
	for _, job := range jobs {
		if TypeOf(job.Role) == typeNames[name] {
			found = append(found, job)
		}
	}
	return found
}
