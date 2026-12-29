package rpc

import (
	"context"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerSmsjobs() {
	r.register(&tl.SmsjobsIsEligibleToJoinRequest{}, r.smsjobsEligible)
	r.register(&tl.SmsjobsJoinRequest{}, r.smsjobsBoolOK)
	r.register(&tl.SmsjobsLeaveRequest{}, r.smsjobsBoolOK)
	r.register(&tl.SmsjobsUpdateSettingsRequest{}, r.smsjobsBoolOK)
	r.register(&tl.SmsjobsGetStatusRequest{}, r.smsjobsGetStatus)
	r.register(&tl.SmsjobsGetSmsJobRequest{}, r.smsjobsGetSmsJob)
	r.register(&tl.SmsjobsFinishJobRequest{}, r.smsjobsFinishJob)
}

func (r *Router) smsjobsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) smsjobsEligible(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.SmsjobsEligibleToJoin{
		TermsUrl:       "https://t.me/tos",
		MonthlySentSms: 0,
	}, nil
}

func (r *Router) smsjobsGetStatus(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.SmsjobsStatus{
		AllowInternational: true,
		RecentRemains:      100,
		TermsUrl:           "https://t.me/tos",
	}, nil
}

func (r *Router) smsjobsGetSmsJob(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.SmsjobsGetSmsJobRequest)
	row, _ := r.store.GetNextSMSJob(ctx, uid, in.JobId)
	return &tl.SmsJob{
		JobId:       row.JobID,
		PhoneNumber: row.Phone,
		Text:        row.Text,
	}, nil
}

func (r *Router) smsjobsFinishJob(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.SmsjobsFinishJobRequest)
	st := "done"
	if in.Error != nil && *in.Error != "" {
		st = "failed"
	}
	_ = r.store.FinishSMSJob(ctx, in.JobId, st)
	return tl.FromBool(true), nil
}
