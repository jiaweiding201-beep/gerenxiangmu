package dto

type RegisterReq struct{
	Username   string `json:"username" binding:"required,min=3,max=20"`
	//required：该字段必填，不能为空（不能是零值，比如 ""）。
	//binding:"..." 会自动帮你校验长度和必填项。
	Password   string `json:"password" binding:"required,min=6,max=50"`
	Nickname   string `json:"nickname" binding:"max=20"`
	InviteCode string `json:"invite_code"` // 注册鉴权邀请码
}
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
//// UserInfoResp 返回给前端的用户信息（不含密码）
type UserInfoResp struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}
// LoginResp 登录成功后返回 Token 和用户信息
type LoginResp struct {
	Token string       `json:"token"`
	User  UserInfoResp `json:"user"`
}