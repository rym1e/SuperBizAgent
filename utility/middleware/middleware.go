package middleware

import "github.com/gogf/gf/v2/net/ghttp"

// CORSMiddleware 处理CORS跨域请求
func CORSMiddleware(r *ghttp.Request) {
	// 设置默认的CORS响应头，允许跨域请求
	r.Response.CORSDefault()
	// 继续执行下一个中间件或处理器
	r.Middleware.Next()
}

func ResponseMiddleware(r *ghttp.Request) {
	// 执行后续的中间件和路由处理器
	r.Middleware.Next()

	var (
		msg string                   // 定义响应消息变量
		res = r.GetHandlerResponse() // 获取处理器的返回结果
		err = r.GetError()           // 获取处理过程中的错误
	)
	// 判断是否存在错误，决定返回的消息内容
	if err != nil {
		msg = err.Error() // 如果有错误，将错误信息作为响应消息
	} else {
		msg = "OK" // 没有错误则返回"OK"
	}
	// 将结构化的响应数据以JSON格式写入HTTP响应
	r.Response.WriteJson(Response{
		Message: msg, // 响应消息（错误信息或"OK"）
		Data:    res, // 实际的业务处理结果
	})
}

type Response struct {
	Message string      `json:"message" dc:"消息提示"`
	Data    interface{} `json:"data"    dc:"执行结果"`
}
