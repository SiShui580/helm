# Helm新增功能说明

## 1. 后端API服务器

### 1.1 启动服务器
```bash
helm server --port 8080
```

### 1.2 API端点

#### 1.2.1 版本回滚接口
```
POST /api/rollback
参数:
- release: 发布名称
- version: 回滚版本号
```

#### 1.2.2 Chart自动化测试接口
```
POST /api/chart/test
参数:
- chartPath: Chart文件路径
```

## 2. 前端仪表盘

### 2.1 安装依赖
```bash
cd frontend
npm install
```

### 2.2 启动开发服务器
```bash
npm run dev
```

### 2.3 构建生产版本
```bash
npm run build
```

### 2.4 功能模块

#### 2.4.1 团队协作评审面板
- 版本回滚功能
- Chart自动化测试
- 实时状态反馈

#### 2.4.2 部署流程可视化
- 部署步骤展示
- 进度可视化
- 历史记录查询

## 3. CI/CD流水线

### 3.1 工作流配置
- 自动构建后端和前端
- 运行单元测试
- 生成测试覆盖率报告
- 自动部署到生产环境

### 3.2 触发条件
- 推送代码到main或dev分支
- 提交Pull Request到main分支

## 4. 使用示例

### 4.1 回滚版本
```bash
curl -X POST http://localhost:8080/api/rollback -d "release=myapp&version=2"
```

### 4.2 测试Chart
```bash
curl -X POST http://localhost:8080/api/chart/test -d "chartPath=./mychart"
```

### 4.3 访问前端仪表盘
```
http://localhost:3000
```