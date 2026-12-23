# GinFramework
做一个基于gin单体项目的框架出来
用于快速构建项目
可以拿来直接用

gin + mysql + redis

# 目录结构

```
├── api
│   ├── controller    # 路由注册、请求入口
│   ├── dao           # 数据库操作、数据实例
│   ├── errorEnum     # 公共错误枚举
│   └── logic         # 业务逻辑实现
├── config            # 配置加载、注入逻辑
├── handler           # 公共中间件（日志、鉴权、限流、异常捕获等）
├── pkg               # 公共工具包
├── serve             # gin 服务启动封装
├── config.yaml       # 基础公共配置
├── config_dev.yaml   # 开发环境配置
├── config_pro.yaml   # 生产环境配置
└── main.go           # 项目入口启动文件
```