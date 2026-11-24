# Career-forum 部署指南

用 Docker 把整个网站（前端、后端、MySQL、Redis）部署到一台云服务器上。
第一次部署大约需要 30 到 60 分钟，以后更新只要两条命令。

```
浏览器 ──80端口──▶ web（Nginx：网页 + 转发 /api）──▶ backend（Go）──▶ mysql / redis
```

只有 web 的 80 端口对外开放，数据库和 Redis 外网访问不到。

---

## 第一步：买一台云服务器

**推荐配置**

| 项目 | 选择 |
|---|---|
| 地区 | 日本（东京）。日本或海外节点不需要做中国的 ICP 备案 |
| 系统 | Ubuntu 22.04 或 24.04 |
| 配置 | 至少 2 核 CPU、2GB 内存（MySQL 比较吃内存，1GB 容易出问题） |
| 硬盘 | 20GB 以上 |

**可以选的服务商（任选一个）**：AWS Lightsail、ConoHa VPS、Sakura VPS、Vultr、阿里云国际版（日本节点）、腾讯云国际版（东京）等。价格大致在每月几百日元到一千多日元之间，以官网为准。

**买的时候注意**

1. 登录方式选 **SSH 密钥**（比密码安全）。按服务商的说明生成并下载密钥。
2. 防火墙 / 安全组只放行两个端口：**22**（SSH 登录）和 **80**（网站）。以后配 HTTPS 时再加 **443**。
3. 记下服务器的 **公网 IP**。

---

## 第二步：把代码放到 GitHub

在本机的 `D:\Career-forum` 目录下执行（第一次需要先在 GitHub 网站上新建一个空仓库，建议设成 **Private 私有**）：

```powershell
git init
git add .
git status
```

**提交前一定要检查 `git status` 的输出里没有这些文件**：`config.yaml`、`.env`、`node_modules`、`*.log`、`*.exe`、备份文件夹。它们已经写在 `.gitignore` 里，正常情况下不会出现。

确认没问题后：

```powershell
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/你的用户名/仓库名.git
git push -u origin main
```

---

## 第三步：登录服务器并安装 Docker

在本机 PowerShell 里登录服务器（把路径和 IP 换成你自己的）：

```powershell
ssh -i C:\路径\你的密钥.pem ubuntu@服务器IP
```

> 用户名不一定是 `ubuntu`，有的服务商是 `root`，以服务商的说明为准。

登录后，在服务器上安装 Docker：

```bash
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER
```

执行完**退出再重新登录一次**，让权限生效，然后检查：

```bash
docker --version
docker compose version
```

---

## 第四步：把代码下载到服务器

**公开仓库**：

```bash
git clone https://github.com/你的用户名/仓库名.git career-forum
cd career-forum
```

**私有仓库**：GitHub 不支持用账号密码克隆，需要先在 GitHub 的 Settings → Developer settings → Personal access tokens 里创建一个只读的 token，克隆时用它代替密码。

---

## 第五步：创建配置文件 .env

```bash
cp .env.example .env
```

生成两个随机密码：

```bash
openssl rand -base64 36
openssl rand -base64 36
```

编辑 `.env`，把两个 `CHANGE_ME` 分别换成刚才生成的两串字符：

```bash
nano .env
```

> nano 里修改完按 `Ctrl + O` 保存，回车确认，再按 `Ctrl + X` 退出。

这个文件只存在服务器上，不要发给别人，也不要上传到 GitHub。

---

## 第六步：启动网站

```bash
docker compose up -d --build
```

第一次会下载镜像并编译，大约需要 5 到 10 分钟。完成后检查状态：

```bash
docker compose ps
```

四个服务（mysql、redis、backend、web）都显示 `running` / `healthy` 就成功了。

在浏览器打开 `http://服务器IP`，就能看到网站。注册一个账号试试发帖。

---

## 日常操作

| 要做什么 | 命令（在服务器的 career-forum 目录下执行） |
|---|---|
| 更新代码后重新部署 | `git pull` 然后 `docker compose up -d --build` |
| 查看后端日志 | `docker compose logs -f backend` |
| 查看所有服务状态 | `docker compose ps` |
| 重启网站 | `docker compose restart` |
| 停止网站 | `docker compose down` |
| 进入数据库 | `docker compose exec mysql mysql -uroot -p bluebell`（密码是 .env 里的 MYSQL_PASSWORD） |

**⚠️ 千万不要执行 `docker compose down -v`**：`-v` 会删除数据卷，所有用户、帖子和点赞数据会被永久删除。

---

## 备份数据库

建议定期执行，把备份文件下载到本机保存：

```bash
docker compose exec mysql sh -c 'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" bluebell' > backup-$(date +%F).sql
```

> Redis 里存的是帖子排序和点赞数据，已经开启了持久化，存在 `redis-data` 数据卷里。

---

## 下一步：域名和 HTTPS

目前网站是 `http://`，登录时密码以明文传输。**内测阶段可以先这样用，正式公开前必须配置 HTTPS**：

1. 买一个域名，在域名服务商那里添加一条 A 记录，指向服务器 IP。
2. 防火墙放行 443 端口。
3. 配置免费的 Let's Encrypt 证书（到这一步时可以再找我，我帮你改配置）。

---

## 常见问题

**网页打不开**
- 检查服务器的防火墙 / 安全组有没有放行 80 端口。
- `docker compose ps` 看 web 服务是否在运行。

**网页能打开，但登录或加载帖子失败**
- `docker compose logs backend` 查看后端报错。
- 最常见的原因是 `.env` 里的 `JWT_SECRET` 不足 32 个字符，后端会拒绝启动。

**修改了 .env 里的 MYSQL_PASSWORD 后连不上数据库**
- MySQL 的密码只在**第一次**创建数据卷时生效。之后要改密码，需要进数据库用 SQL 修改，不能只改 .env。

**MySQL 启动失败或服务器很卡**
- 内存不足。换 2GB 以上内存的服务器，或者给服务器加 swap。
