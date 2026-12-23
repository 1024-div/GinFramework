# GinFramework
做一个基于gin单体项目的框架出来
用于快速构建项目
可以拿来直接用

gin + mysql + redis

# 目录结构

[//]: # (项目目录结构)
    ├── api
    │   ├── controller    # 路由注册与请求入口
    │   ├── dao           # 数据库处理、数据模型实例
    │   ├── errorEnum     # 业务错误码枚举
    │   └── logic         # 核心业务逻辑
    ├── config            # 配置解析、注入相关代码
    ├── handler           # 全局中间件
    ├── pkg               # 通用工具函数
    ├── serve             # Gin 服务初始化、启动逻辑
    ├── config.yaml       # 基础配置
    ├── config_dev.yaml   # 开发环境配置
    ├── config_pro.yaml   # 生产环境配置
    └── main.go           # 程序入口
