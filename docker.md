### 查看正在运行的容器

docker ps

只会显示状态为 Up 的容器。

### 查看全部容器

包括已经停止的容器：

docker ps -a

也可以写成：

docker container ls -a

重点看这些列：

CONTAINER ID IMAGE STATUS NAMES

• Up ...：正在运行
• Exited (...)：已经停止
• NAMES：容器名称，后续可以用名称操作

### 查看某个容器日志

docker logs -f 容器名

例如：

docker logs -f redis

### 停止容器

docker stop 容器名

例如：

docker stop redis

### 删除容器

容器必须先停止：

docker stop 容器名
docker rm 容器名

也可以直接强制停止并删除：

docker rm -f 容器名

-f 要谨慎使用，它会直接停止正在运行的容器。

### 删除所有已经停止的容器

docker container prune

因为它清理的范围更大，可能包含不用的网络、镜像和缓存。

### 如果容器是 Compose 创建的

在有 compose.yaml 的项目目录中：

docker compose ps -a
docker compose stop email
docker compose rm email
docker compose down

其中：

docker compose down

会删除当前 Compose项目的容器和网络，但通常不会删除镜像。

不要轻易使用：

docker compose down -v

因为 -v会连数据卷一起删除，Redis、数据库数据可能因此丢失。

你现在可以先执行：

docker ps -a

在项目根目录执行：

---

docker compose up -d

查看状态：

docker compose ps

查看日志：

docker compose logs -f consul

浏览器打开：

<http://localhost:8500/ui>

停止但保留容器：

docker compose stop

重新启动：

docker compose start

停止并删除这个 Compose 创建的容器：

docker compose down

---

docker stats

它会持续刷新，按 Ctrl+C 退出。

只看 Consul：

docker stats consul

只查看一次：

docker stats --no-stream consul

输出中的主要字段：

CPU % CPU 占用率
MEM USAGE / LIMIT 内存使用量 / 内存上限
MEM% 内存占比
NET I/O 网络收发量
BLOCK I/O 磁盘读写量
PIDS 容器中的进程数

官方说明：docker stats

如果是 Compose 管理的服务，也可以：

docker compose stats
docker compose stats --no-stream

查看 Docker 整体磁盘占用：

docker system df

查看详细磁盘占用：

docker system df -v

官方说明：docker system df

查看容器自身的可写层大小：

docker ps --size

注意，这不是镜像总大小，只是容器运行过程中额外写入的数据。

查看容器内部进程：

docker top consul

查看 Consul 当前配置和资源限制：

docker inspect consul

你现在可以先启动 Consul：

docker compose up -d

然后执行：

docker stats --no-stream consul

如果容器没有运行，docker stats 不会返回实时资源数据。

---

进入 Redis 容器：

docker compose exec redis sh

--
docker compose restart web-service && docker logs -f web-service
