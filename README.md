# GinFramework
做一个基于gin单体项目的框架出来
用于快速构建项目
可以拿来直接用

gin + mysql + redis

# 目录结构

[//]: # (项目目录结构)
    api
        |-controller    # 路由注册和请求入口
        |-dao           # 数据库处理和请求实例文件
        |-errorEnum     # 公共错误枚举
        |-logic         # 实际逻辑处理
    config              # 项目配置注入文件
    handler             # 公共中间件
    pkg                 # 公共工具
    serve               # gin服务启动文件
    config.ymal         # 基础配置文件
    config_dev.ymal     # 开发环境配置文件
    config_pro.yaml     # 生成环境配置文件
    main.go             # 项目启动文件