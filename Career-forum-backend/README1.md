# Bluebell

Go + Gin フレームワークで開発したコミュニティ掲示板バックエンド。ユーザー登録・ログイン、投稿の作成、コミュニティ閲覧、投票・ランキングなどの主要機能を提供します。

## 技術スタック

| コンポーネント | ライブラリ / バージョン |
|---|---|
| Web フレームワーク | Gin v1.10 |
| データベース | MySQL + sqlx |
| キャッシュ | Redis (go-redis v9) |
| 認証 | JWT (golang-jwt v4) |
| ログ | Zap + Lumberjack |
| 設定管理 | Viper |
| ID 生成 | Snowflake アルゴリズム |
| API ドキュメント | Swagger (swaggo) |
| ホットリロード | Air |
| Go バージョン | 1.24.2 |

---

## プロジェクト構成

```
bluebell/
├── main.go                  # エントリーポイント
├── config.yaml              # 設定ファイル
├── Makefile                 # ビルドスクリプト
├── .air.conf                # Air ホットリロード設定
│
├── settings/                # 設定読み込み（viper）
├── logger/                  # ログ初期化 + Gin ミドルウェア
├── routes/                  # ルーティング登録
├── middlewares/             # JWT 認証ミドルウェア
│
├── controller/              # コントローラー層：パラメータバインド・バリデーション・レスポンス
│   ├── user.go              # 登録・ログイン
│   ├── post.go              # 投稿の CRUD・ランキング
│   ├── community.go         # コミュニティ一覧・詳細
│   ├── vote.go              # 投票
│   ├── request.go           # ページネーションパラメータ解析
│   ├── response.go          # 共通レスポンス定義
│   ├── code.go              # ビジネスエラーコード定義
│   └── validator.go         # バリデーターの翻訳設定
│
├── logic/                   # ビジネスロジック層
│   ├── user.go              # 登録・ログインロジック
│   ├── Post.go              # 投稿ロジック（データ集約・ソート）
│   ├── community.go         # コミュニティロジック
│   └── vote.go              # 投票ロジック
│
├── dao/
│   ├── mysql/               # MySQL データアクセス層
│   │   ├── mysql.go         # 接続初期化
│   │   ├── user.go          # ユーザーの CRUD
│   │   ├── Post.go          # 投稿の CRUD
│   │   ├── community.go     # コミュニティ検索
│   │   └── error_code.go    # DB エラー定義
│   └── redis/               # Redis データアクセス層
│       ├── redis.go         # 接続初期化
│       ├── keys.go          # キー定数定義
│       ├── post.go          # 投稿 ZSet 操作（時間・スコアソート）
│       └── vote.go          # 投票ロジック（スコア計算）
│
├── models/                  # データモデル
│   ├── user.go
│   ├── Post.go
│   ├── community.go
│   ├── params.go            # リクエストパラメータ構造体
│   └── create_table.sql     # テーブル作成 SQL
│
├── pkg/
│   ├── pkg.go               # Snowflake ID 生成
│   └── jwt/jwt.go           # JWT 生成・解析
│
└── docs/                    # Swagger 自動生成ドキュメント
```

---

## クイックスタート

### 前提条件

- Go 1.24+
- MySQL 5.7+
- Redis 6+

### 1. データベースの初期化

```sql
CREATE DATABASE bluebell DEFAULT CHARACTER SET utf8mb4;
USE bluebell;
```

`models/create_table.sql` の CREATE 文を実行してください。

### 2. 設定ファイルの編集

`config.yaml` を編集し、ローカルの DB・Redis 接続情報を入力します：

```yaml
name: "bluebell"
mode: "dev"        # dev | release
port: 8081

mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "your_password"
  dbname: "bluebell"

redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  db: 0
```

### 3. プロジェクトの起動

```bash
# 依存関係のインストール
go mod tidy

# 直接実行（設定ファイルのパスが必要）
go run main.go config.yaml

# Air でホットリロード（開発環境推奨）
air

# ビルドして実行
go build -o bluebell.exe .
./bluebell.exe config.yaml
```

### 4. API ドキュメントの確認

起動後、以下にアクセス：[http://127.0.0.1:8081/swagger/index.html](http://127.0.0.1:8081/swagger/index.html)

---

## API 一覧

すべてのエンドポイントは `/api/v1` をプレフィックスとします。

認証が必要なエンドポイントは、リクエストヘッダーに以下を付与してください：
```
Authorization: Bearer <token>
```

### ユーザー

| メソッド | パス | 認証 | 説明 |
|---|---|---|---|
| POST | `/api/v1/sign` | 不要 | ユーザー登録 |
| POST | `/api/v1/login` | 不要 | ログイン（JWT Token を返却） |

**登録リクエストボディ**
```json
{
  "username": "yamada",
  "password": "123456",
  "rePassword": "123456"
}
```

**ログインレスポンス**
```json
{
  "code": 1000,
  "msg": "success",
  "data": {
    "user_id": "123456789",
    "user_name": "yamada",
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

---

### コミュニティ

| メソッド | パス | 認証 | 説明 |
|---|---|---|---|
| GET | `/api/v1/community` | 必要 | コミュニティ一覧を取得 |
| GET | `/api/v1/community/:id` | 必要 | 指定コミュニティの詳細を取得 |

---

### 投稿

| メソッド | パス | 認証 | 説明 |
|---|---|---|---|
| POST | `/api/v1/post` | 必要 | 投稿を作成 |
| GET | `/api/v1/post/:id` | 必要 | 投稿の詳細を取得 |
| GET | `/api/v1/posts/` | 必要 | 投稿一覧（MySQL ページネーション） |
| GET | `/api/v1/posts2` | 必要 | 投稿一覧（時間・スコアソート、コミュニティフィルター対応） |
| GET | `/api/v1/hotposts` | 必要 | ホット投稿ランキング（総票数上位 5 件） |
| GET | `/api/v1/recentlyhotposts` | 必要 | 最近のホット投稿ランキング |

**投稿作成リクエストボディ**
```json
{
  "title": "投稿タイトル",
  "content": "投稿内容",
  "community_id": 1
}
```

**`/posts2` クエリパラメータ**

| パラメータ | 型 | 説明 | 例 |
|---|---|---|---|
| `page` | int | ページ番号（デフォルト: 1） | `1` |
| `size` | int | 1 ページあたりの件数（デフォルト: 10） | `10` |
| `order` | string | ソート順：`time` または `score` | `score` |
| `community_id` | int | コミュニティ ID（省略時は全件） | `2` |

例：`GET /api/v1/posts2?page=1&size=10&order=score&community_id=1`

---

### 投票

| メソッド | パス | 認証 | 説明 |
|---|---|---|---|
| POST | `/api/v1/vote` | 必要 | 投稿に投票する |

**リクエストボディ**
```json
{
  "post_id": "666306532232663040",
  "direction": 1
}
```

| `direction` の値 | 意味 |
|---|---|
| `1` | 賛成票 |
| `-1` | 反対票 |
| `0` | 投票を取り消す |

> 投稿から 1 年が経過すると投票できなくなります。

---

## 共通レスポンス形式

```json
{
  "code": 1000,
  "msg":  "success",
  "data": {}
}
```

**主なエラーコード**

| エラーコード | 内容 |
|---|---|
| 1000 | 成功 |
| 1001 | パラメータエラー |
| 1002 | ユーザーがすでに存在する |
| 1003 | ユーザー名またはパスワードが正しくない |
| 1004 | ユーザーが存在しない |
| 1005 | ログインが必要 |
| 1006 | 無効な Token |
| 1007 | サーバーがビジー状態 |

---

## 投票アルゴリズムの説明

投稿作成時、Redis に 2 つの Sorted Set を初期化します：

- `bluebell:post:time` — 作成タイムスタンプをスコアとして保存（時間順ソート用）
- `bluebell:post:score` — 初期値は作成タイムスタンプ、投票のたびに更新

投票ごとに `post:score` を以下のルールで更新します：

| 操作 | スコア変化 |
|---|---|
| 初回賛成 | +432 |
| 反対から賛成に変更 | +864（+432×2） |
| 初回反対 | -432 |
| 賛成から反対に変更 | -864 |
| 投票取り消し | ±432（元に戻す） |

コミュニティ内の投稿ソートは、Redis の `ZINTERSTORE` でコミュニティ Set とグローバル ZSet の積集合を取ることで実現しています。
