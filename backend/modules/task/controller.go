package task

import (
	"fmt"
	"planflow/internal/middleware"
	"planflow/modules/completed"
	"planflow/pkg/response"
	"time"

	"github.com/kataras/iris/v12"
)

// CalendarEvent 日历事件（统一任务与已完成任务格式）
type CalendarEvent struct {
	ID          string     `json:"id"`           // 唯一标识，如 task-1 / completed-1
	TaskID      uint       `json:"task_id"`      // 原始 id，供前端引用
	Title       string     `json:"title"`
	PlanStartAt *time.Time `json:"plan_start_at"`
	PlanEndAt   *time.Time `json:"plan_end_at"`
	Status      int        `json:"status"`
	Source      string     `json:"source"` // task | completed
}

func RegisterRoutes(party iris.Party) {
	r := party.Party("/tasks", middleware.Auth())
	r.Get("/", list)
	r.Get("/calendar", listForCalendar)
	r.Post("/", create)
	r.Get("/{id:uint}", getByID)
	r.Put("/{id:uint}", update)
	r.Delete("/{id:uint}", delete)
	r.Post("/{id:uint}/complete", complete)
	r.Post("/{id:uint}/overdue-review", overdueReview)
	// 子任务
	r.Get("/{id:uint}/subtasks", listSubtasks)
	r.Post("/{id:uint}/subtasks", createSubtask)
	r.Put("/{id:uint}/subtasks/{subId:uint}", updateSubtask)
	r.Delete("/{id:uint}/subtasks/{subId:uint}", deleteSubtask)
}

func list(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	page := ctx.URLParamIntDefault("page", 1)
	pageSize := ctx.URLParamIntDefault("page_size", 20)
	planWeek := ctx.URLParam("plan_week")
	list, total, err := List(userID, page, pageSize, planWeek)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Page(ctx, list, total, page, pageSize)
}

func listForCalendar(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	startDate := ctx.URLParam("start")
	endDate := ctx.URLParam("end")
	if startDate == "" || endDate == "" {
		response.Error(ctx, 400, "缺少 start 或 end 参数")
		return
	}
	// 未完成任务（有计划时间的）
	taskList, err := ListByDateRange(userID, startDate, endDate)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	// 已完成任务（按完成时间在范围内）
	completedList, err := completed.ListByDateRange(userID, startDate, endDate)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	events := make([]CalendarEvent, 0, len(taskList)+len(completedList))
	for _, t := range taskList {
		events = append(events, CalendarEvent{
			ID:          "task-" + fmt.Sprintf("%d", t.ID),
			TaskID:      t.ID,
			Title:       t.Title,
			PlanStartAt: t.PlanStartAt,
			PlanEndAt:   t.PlanEndAt,
			Status:      t.Status,
			Source:      "task",
		})
	}
	for _, c := range completedList {
		start := c.CompletedAt
		end := c.CompletedAt.Add(time.Hour)
		events = append(events, CalendarEvent{
			ID:          "completed-" + fmt.Sprintf("%d", c.ID),
			TaskID:      c.ID,
			Title:       c.Title,
			PlanStartAt: &start,
			PlanEndAt:   &end,
			Status:      2,
			Source:      "completed",
		})
	}
	response.Success(ctx, events)
}

func create(ctx iris.Context) {
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto CreateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := Create(userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func getByID(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	item, err := GetByID(id, userID)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func update(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto UpdateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := Update(id, userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func delete(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	if err := Delete(id, userID); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}

func complete(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	if err := Complete(id, userID); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "已完成", nil)
}

func overdueReview(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto OverdueReviewDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	if err := SubmitOverdueReview(id, userID, &dto); err != nil {
		response.HandleError(ctx, err)
		return
	}
	actionMsg := "已放回期望池"
	if dto.Action == OverdueActionAbandon {
		actionMsg = "已标记放弃"
	}
	response.SuccessWithMsg(ctx, actionMsg, nil)
}

func listSubtasks(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	list, err := ListSubtaskByTaskID(id, userID)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, list)
}

func createSubtask(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto SubtaskCreateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := CreateSubtask(id, userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func updateSubtask(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	subId, ok := response.MustGetUintParam(ctx, "subId")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	var dto SubtaskUpdateDTO
	if !response.BindAndValidate(ctx, &dto) {
		return
	}
	item, err := UpdateSubtask(subId, id, userID, &dto)
	if err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.Success(ctx, item)
}

func deleteSubtask(ctx iris.Context) {
	id, ok := response.MustGetUintParam(ctx, "id")
	if !ok {
		return
	}
	subId, ok := response.MustGetUintParam(ctx, "subId")
	if !ok {
		return
	}
	userID := ctx.Values().GetUintDefault("user_id", 0)
	if err := DeleteSubtask(subId, id, userID); err != nil {
		response.HandleError(ctx, err)
		return
	}
	response.SuccessWithMsg(ctx, "删除成功", nil)
}
