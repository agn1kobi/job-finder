package query

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

const CompaniesOnAPage = 50

// Companies starts counting the pages at 1.
func (q *Queries) Companies(ctx context.Context, group, search string, page int) (list CompanyList, err error) {
	counts, err := q.CompanyStore.Count(ctx, search)
	if err != nil {
		return list, err
	}
	all, err := q.CompanyStore.OnRegister(ctx, search)
	if err != nil {
		return list, err
	}
	toCheck, from := company.ToCheck(all), (page-1)*CompaniesOnAPage
	list = CompanyList{All: counts.All, Mine: counts.Mine, Broken: counts.Broken, Refused: counts.Refused, ToCheck: len(toCheck)}
	found := toCheck[min(from, len(toCheck)):min(from+CompaniesOnAPage, len(toCheck))]
	if company.Group(group) != company.Check {
		if found, err = q.CompanyStore.List(ctx, company.Group(group), search, from, CompaniesOnAPage); err != nil {
			return list, err
		}
	}
	for _, one := range found {
		list.Companies = append(list.Companies, answerCompany(one))
	}
	return list, q.addWork(ctx, list.Companies)
}

func (q *Queries) addWork(ctx context.Context, companies []Company) error {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return err
	}
	applications, err := q.answerAll(ctx, log)
	if err != nil {
		return err
	}
	byID := map[string]*Company{}
	for i := range companies {
		byID[companies[i].ID] = &companies[i]
	}
	var mine []string
	for _, item := range applications {
		if at := byID[item.CompanyID]; at != nil {
			at.Applications = append(at.Applications, item)
			mine = append(mine, at.ID)
		}
	}
	jobs, err := q.Jobs.OpenAt(ctx, mine...)
	for _, job := range application.PickJobs(vacancy.Fitting(jobs), log.Entries(), len(jobs)) {
		at := byID[job.CompanyID]
		at.Jobs = append(at.Jobs, answerJob(job))
	}
	return err
}
