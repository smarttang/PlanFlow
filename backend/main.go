package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"planflow/config"
	"planflow/internal/middleware"
	"planflow/modules/auth"
	"planflow/modules/completed"
	"planflow/modules/department"
	"planflow/modules/daily_report"
	"planflow/modules/expectation"
	"planflow/modules/job"
	"planflow/modules/menu"
	"planflow/modules/permission"
	"planflow/modules/report"
	"planflow/modules/role"
	"planflow/modules/system"
	"planflow/modules/system_config"
	"planflow/modules/task"
	"planflow/modules/user"

	"github.com/kataras/iris/v12"
)

func main() {
	config.InitConfig()
	config.InitDB()
	defer config.CloseDB()

	// AutoMigrate
	config.DB.AutoMigrate(
		&user.User{},
		&department.Department{},
		&role.Role{},
		&menu.Menu{},
		&permission.Permission{},
		&user.UserRole{},
		&role.RolePermission{},
		&role.RoleDataScope{},
		&expectation.Expectation{},
		&expectation.ExpectationSubtask{},
		&task.Task{},
		&task.TaskSubtask{},
		&completed.CompletedTask{},
		&job.Job{},
		&task.TaskOverdueLog{},
		&system_config.SystemConfig{},
		&daily_report.DailyReportTemplate{},
		&daily_report.DailyReport{},
	)

	// Seed default admin if not exists
	seedAdmin()
	// Seed RBAC: roles, permissions, user-role, role-permission
	seedRBAC()
	// Seed daily report templates
	seedDailyReportTemplates()

	app := iris.New()
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())
	app.Use(middleware.CORS())

	app.Get("/", func(ctx iris.Context) {
		ctx.JSON(iris.Map{
			"message": "Welcome to " + config.GlobalConfig.App.Name,
			"docs":    "/health",
		})
	})

	app.Get("/health", func(ctx iris.Context) {
		ctx.JSON(iris.Map{
			"status":  "ok",
			"app":     config.GlobalConfig.App.Name,
			"env":     config.GlobalConfig.App.Env,
			"version": "v1.1.1",
		})
	})

	api := app.Party("/api/v1")
	auth.RegisterRoutes(api.Party("/auth"))
	system.RegisterRoutes(api)
	system_config.RegisterRoutes(api)
	expectation.RegisterRoutes(api)
	task.RegisterRoutes(api)
	completed.RegisterRoutes(api)
	job.RegisterInternalRoutes(api)
	report.RegisterRoutes(api)

	addr := fmt.Sprintf(":%s", config.GlobalConfig.App.Port)
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		<-ch
		log.Println("正在关闭服务...")
		app.Shutdown(nil)
	}()

	log.Printf("服务启动在 http://localhost%s", addr)
	log.Printf("健康检查: http://localhost%s/health", addr)

	if err := app.Listen(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func seedAdmin() {
	adminUsername := "admin"
	var u user.User
	err := config.DB.Where("username = ?", adminUsername).First(&u).Error
	if err == nil {
		return // admin 已存在
	}
	// 兼容旧数据：按 email 查找并补全 username
	var oldUser user.User
	if config.DB.Where("email = ?", "admin@workbench.local").First(&oldUser).Error == nil {
		oldUser.Username = &adminUsername
		if oldUser.RealName == "" {
			oldUser.RealName = "管理员"
		}
		config.DB.Save(&oldUser)
		log.Printf("已为 admin@workbench.local 补全 username=admin")
		return
	}
	hashed, _ := user.HashPassword("Admin123")
	newUser := &user.User{
		Username: &adminUsername,
		Name:     "管理员",
		RealName: "管理员",
		Email:    "admin@workbench.local",
		Password: hashed,
		Status:   1,
	}
	config.DB.Create(newUser)
	log.Printf("默认管理员已创建: admin / Admin123")
}

func seedRBAC() {
	// 1. Admin 角色（若不存在）
	var adminRole role.Role
	if err := config.DB.Where("code = ?", "admin").First(&adminRole).Error; err != nil {
		config.DB.Model(&role.Role{}).Where("1=1").Update("is_default", false)
		adminRole = role.Role{
			Code:        "admin",
			Name:        "管理员",
			Description: "系统管理员，拥有所有权限",
			IsDefault:   true,
		}
		config.DB.Create(&adminRole)
		log.Printf("已创建 admin 角色")
	} else {
		config.DB.Model(&role.Role{}).Where("1=1").Update("is_default", false)
		config.DB.Model(&adminRole).Updates(map[string]interface{}{"is_default": true, "name": "管理员", "description": "系统管理员，拥有所有权限"})
	}

	// 2. 基础权限（若不存在）
	basePerms := []struct {
		Code      string
		Name      string
		PermType  string
		SortOrder int
		Desc      string
	}{
		{"expectation:view", "期望查看", "function", 0, "查看期望清单"},
		{"expectation:create", "期望新增", "function", 1, "新增期望"},
		{"expectation:update", "期望编辑", "function", 2, "编辑期望"},
		{"expectation:delete", "期望删除", "function", 3, "删除期望"},
		{"task:view", "任务查看", "function", 10, "查看执行任务"},
		{"task:create", "任务新增", "function", 11, "新增任务"},
		{"task:update", "任务编辑", "function", 12, "编辑任务"},
		{"task:delete", "任务删除", "function", 13, "删除任务"},
		{"system:users", "用户管理", "menu", 100, "系统用户管理"},
		{"system:roles", "角色管理", "menu", 101, "系统角色管理"},
		{"system:permissions", "权限管理", "menu", 102, "功能与数据权限"},
	}
	for _, p := range basePerms {
		var exist permission.Permission
		if config.DB.Where("code = ?", p.Code).First(&exist).Error != nil {
			config.DB.Create(&permission.Permission{
				Code:        p.Code,
				Name:        p.Name,
				Type:        p.PermType,
				SortOrder:   p.SortOrder,
				Description: p.Desc,
				Disabled:    false,
			})
		}
	}

	// 3. Admin 用户关联到 admin 角色
	var adminUser user.User
	if config.DB.Where("username = ?", "admin").First(&adminUser).Error == nil {
		var ur user.UserRole
		if config.DB.Where("user_id = ? AND role_id = ?", adminUser.ID, adminRole.ID).First(&ur).Error != nil {
			config.DB.Create(&user.UserRole{UserID: adminUser.ID, RoleID: adminRole.ID})
			log.Printf("已关联 admin 用户到 admin 角色")
		}
	}

	// 4. 为 admin 角色分配全部权限
	var perms []permission.Permission
	config.DB.Find(&perms)
	for _, p := range perms {
		var rp role.RolePermission
		if config.DB.Where("role_id = ? AND permission_id = ?", adminRole.ID, p.ID).First(&rp).Error != nil {
			config.DB.Create(&role.RolePermission{
				RoleID:       adminRole.ID,
				PermissionID: p.ID,
				CanCreate:    true,
				CanRead:      true,
				CanUpdate:    true,
				CanDelete:    true,
			})
		}
	}
	if len(perms) > 0 {
		log.Printf("已为 admin 角色分配 %d 项权限", len(perms))
	}
}

func seedDailyReportTemplates() {
	var count int64
	config.DB.Model(&daily_report.DailyReportTemplate{}).Count(&count)
	if count > 0 {
		return
	}
	templates := []daily_report.DailyReportTemplate{
		{Name: "简洁版", ContentTemplate: "【日报】{{date}}\n今日完成 {{total_count}} 项任务。\n\n{{tasks}}", SortOrder: 1},
		{Name: "详细版", ContentTemplate: "【每日工作汇报】{{date}}\n\n完成任务（共 {{total_count}} 项，合计 {{total_hours}} 小时）：\n{{tasks}}\n", SortOrder: 2},
		{Name: "Markdown版", ContentTemplate: "## 日报 {{date}}\n\n### 完成任务 ({{total_count}} 项)\n\n{{tasks}}\n\n---\n*工时合计: {{total_hours}}h*", SortOrder: 3},
		{Name: "邮件友好版", ContentTemplate: "您好，\n\n{{date}} 工作汇报如下：\n\n完成任务 {{total_count}} 项，工时 {{total_hours}} 小时。\n\n详情：\n{{tasks}}\n\n此致", SortOrder: 4},
		{Name: "工时汇总版", ContentTemplate: "【工时汇总】{{date}}\n总工时：{{total_hours}} 小时 | 任务数：{{total_count}}\n\n{{tasks}}", SortOrder: 5},
	}
	for i := range templates {
		config.DB.Create(&templates[i])
	}
	log.Printf("已插入 %d 套日报模板", len(templates))
}
