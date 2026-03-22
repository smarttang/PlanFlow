package job

import (
	"planflow/internal/middleware"
	"planflow/modules/completed"
	"planflow/modules/daily_report"
	"planflow/modules/system_config"
	"planflow/modules/task"
	"planflow/modules/user"
	"planflow/pkg/response"

	"github.com/kataras/iris/v12"
)

func RegisterInternalRoutes(party iris.Party) {
	r := party.Party("/internal", middleware.WorkerAuth())
	r.Post("/jobs/claim", claimJob)
	r.Post("/jobs/{id:uint}/complete", completeJob)
	r.Post("/jobs/{id:uint}/fail", failJob)
	r.Get("/completed", internalCompletedList)
	r.Get("/tasks/stale", internalTasksStale) // 需在 /tasks 之前注册
	r.Get("/tasks", internalTasksList)
	r.Get("/config/smtp", internalConfigSMTP)
	r.Get("/daily-report-templates", internalDailyReportTemplates)
	r.Post("/daily-reports", internalDailyReportsCreate)
}

func claimJob(ctx iris.Context) {
	var body struct {
		Type string `json:"type"`
	}
	if err := ctx.ReadJSON(&body); err != nil || body.Type == "" {
		response.Error(ctx, 400, "缺少 type 参数")
		return
	}
	svc := NewService(NewRepository())
	j, err := svc.ClaimOrCreate(body.Type)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, j)
}

func completeJob(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var body struct {
		Result string `json:"result"`
	}
	_ = ctx.ReadJSON(&body)
	svc := NewService(NewRepository())
	if err := svc.Complete(id, body.Result); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "完成", nil)
}

func failJob(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	var body struct {
		Error string `json:"error"`
	}
	_ = ctx.ReadJSON(&body)
	svc := NewService(NewRepository())
	if err := svc.Fail(id, body.Error); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "已记录失败", nil)
}

func internalCompletedList(ctx iris.Context) {
	date := ctx.URLParam("date")
	if date == "" {
		response.Error(ctx, 400, "缺少 date 参数")
		return
	}
	list, err := completed.ListByDateForWorker(date)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func internalTasksList(ctx iris.Context) {
	date := ctx.URLParam("date")
	if date == "" {
		response.Error(ctx, 400, "缺少 date 参数")
		return
	}
	list, err := task.ListByDateForWorker(date)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func internalDailyReportTemplates(ctx iris.Context) {
	list, err := daily_report.ListTemplates()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func internalDailyReportsCreate(ctx iris.Context) {
	var body struct {
		UserID     uint   `json:"user_id"`
		ReportDate string `json:"report_date"`
		Content    string `json:"content"`
	}
	if err := ctx.ReadJSON(&body); err != nil {
		response.Error(ctx, 400, "请求体解析失败")
		return
	}
	if body.UserID == 0 || body.ReportDate == "" {
		response.Error(ctx, 400, "缺少 user_id 或 report_date")
		return
	}
	// 若已存在则更新，否则创建
	exist, _ := daily_report.GetReportByUserAndDate(body.UserID, body.ReportDate)
	if exist != nil {
		r, err := daily_report.UpdateReport(exist.ID, body.Content)
		if err != nil {
			response.HandleError(ctx, err)
			return
		}
		response.Success(ctx, r)
		return
	}
	r, err := daily_report.CreateReport(body.UserID, body.ReportDate, body.Content)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, r)
}

func internalTasksStale(ctx iris.Context) {
	days := ctx.URLParamIntDefault("days", 3)
	list, err := task.ListStaleForWorker(days)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	// 按 user_id 分组，并附带用户邮箱
	type userTasks struct {
		UserID  uint         `json:"user_id"`
		Email   string       `json:"email"`
		RealName string      `json:"real_name"`
		Tasks   []task.Task  `json:"tasks"`
	}
	groups := make(map[uint]*userTasks)
	for _, t := range list {
		if g, ok := groups[t.UserID]; ok {
			g.Tasks = append(g.Tasks, t)
		} else {
			u, _ := user.GetByID(t.UserID)
			email := ""
			realName := ""
			if u != nil {
				email = u.Email
				realName = u.RealName
				if realName == "" {
					realName = u.Name
				}
			}
			groups[t.UserID] = &userTasks{
				UserID:   t.UserID,
				Email:    email,
				RealName: realName,
				Tasks:    []task.Task{t},
			}
		}
	}
	out := make([]*userTasks, 0, len(groups))
	for _, g := range groups {
		out = append(out, g)
	}
	response.Success(ctx, out)
}

func internalConfigSMTP(ctx iris.Context) {
	cfg, err := system_config.GetSMTPForWorker()
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, cfg)
}
