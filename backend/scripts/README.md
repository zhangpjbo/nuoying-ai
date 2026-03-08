# Scripts

这里放本地启动、初始化数据、导入模板等脚本。

## 本地启动

在仓库根目录准备好 `.env` 后，可以直接运行：

```powershell
powershell -ExecutionPolicy Bypass -File backend\scripts\run-local.ps1
```

启动 worker：

```powershell
powershell -ExecutionPolicy Bypass -File backend\scripts\run-local.ps1 -Worker
```

这个脚本会自动：

- 读取仓库根目录 `.env`
- 设置 Go 临时缓存目录
- 设置 `GOPROXY=https://goproxy.cn,direct`
- 进入 `backend` 目录启动服务
