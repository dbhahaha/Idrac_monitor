package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
)

type UserHandler struct {
	userSvc *usersvc.Service
}

func NewUserHandler(userSvc *usersvc.Service) *UserHandler {
	return &UserHandler{userSvc: userSvc}
}

// List 用户列表
func (h *UserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	keyword := c.Query("keyword")

	list, total, err := h.userSvc.List(page, size, keyword)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

type createUserReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Remark   string `json:"remark"`
}

// Create 创建用户
func (h *UserHandler) Create(c *gin.Context) {
	var req createUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	u, err := h.userSvc.Create(&usersvc.CreateInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     req.Role,
		Remark:   req.Remark,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": u.ID})
}

type updateUserReq struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   *int   `json:"status"`
	Remark   string `json:"remark"`
}

// Update 更新用户
func (h *UserHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		response.BadRequest(c, "id 错误")
		return
	}
	var req updateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.userSvc.Update(id, &usersvc.UpdateInput{
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     req.Role,
		Status:   req.Status,
		Remark:   req.Remark,
	}); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

type resetPwdReq struct {
	NewPassword string `json:"new_password" binding:"required"`
}

// ResetPassword 重置密码
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		response.BadRequest(c, "id 错误")
		return
	}
	var req resetPwdReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.userSvc.ResetPassword(id, req.NewPassword); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// Delete 删除用户
func (h *UserHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		response.BadRequest(c, "id 错误")
		return
	}
	if err := h.userSvc.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
