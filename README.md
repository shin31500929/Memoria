# Memoria

> あなたと過ごした時間を、未来にも残す。

Memoriaは、卒業するアルバイト先のスタッフに向けて制作する、プライベートなデジタルメモリーアルバムです。

写真や思い出、スタッフからのメッセージを一つのアルバムにまとめ、卒業後もいつでも振り返ることができる場所を提供します。

## Overview

実際のアルバムをめくるような体験をWeb上で再現し、写真やメッセージを通じて、共に過ごした時間を振り返ることを目的としています。

- **Project Name:** Memoria
- **Category:** Digital Memory Album
- **Target Users:** 約20〜30名のスタッフ・6名の卒業生
- **Development Period:** December 2026 – January 2027
- **Development Style:** Personal Project

## Features

### 1. Digital Album
- 本をめくるような3Dページフリップ
- PCでの見開き表示
- スマートフォンでの1ページ表示
- 目次・ページ移動

### 2. Photo Memories
- イベント・出来事ごとの写真分類
- 大きな写真と小さな写真を組み合わせたレイアウト
- 写真の拡大表示
- 画像の最適化・遅延読み込み

### 3. Messages
- 卒業生6名それぞれへのメッセージを掲載
- 1メッセージ100文字以内
- 複数のメッセージカードを配置
- スタッフは全員分、卒業生は自分宛てのみ閲覧可能

### 4. Authentication & Access Control
- フルネームと誕生日（MMDD）によるログイン
- 事前登録ユーザーのみログイン可能
- 新規ユーザー登録は開発者のみ実施
- ロールに応じた閲覧権限管理

## Design Concept

**Vintage Café × Memory Book**

温かみのあるカフェの雰囲気と、昔ながらの思い出アルバムを組み合わせたデザインを採用しています。

| Color | Hex |
|---|---|
| Ivory | `#F3EBDD` |
| Kraft | `#B99A78` |
| Coffee | `#76543B` |
| Forest | `#344536` |

## Tech Stack

| Category | Technology |
|---|---|
| Frontend | React |
| Language | TypeScript |
| Build Tool | Vite |
| Styling | Tailwind CSS |
| Page Flip | react-pageflip |
| Backend | Go |
| Web Framework | Gin |
| Data Management | JSON |
| Frontend Hosting | Cloudflare Pages |
| Backend Hosting | Go-compatible Hosting |

## Architecture

FrontendとBackendを分離した構成を採用します。

- **Frontend:** アルバム表示、ページ遷移、写真表示、ログイン画面
- **Backend:** ログイン処理、セッション管理、ユーザー管理、寄せ書きの取得・権限制御
- **Data:** JSONファイルによるユーザー・メッセージ管理
- **Images:** 静的ファイルによる画像管理

## Project Structure

```text
thanks-archive/
├── frontend/
│   ├── public/
│   │   └── images/
│   └── src/
│       ├── components/
│       ├── features/
│       ├── pages/
│       ├── services/
│       ├── types/
│       └── styles/
├── backend/
│   ├── cmd/
│   │   └── api/
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── middleware/
│   │   └── model/
│   ├── data/
│   │   ├── users.json
│   │   └── messages.json
│   └── go.mod
├── docs/
│   ├── requirements.md
│   ├── architecture.md
│   └── data-design.md
├── ABOUT.md
└── README.md
```

## Development Roadmap

| Period | Tasks |
|---|---|
| Week 1 | Environment Setup / Authentication / Data Design |
| Week 2 | Album / Page Flip / Photo & Message Display |
| Week 3 | Responsive Design / Performance Optimization |
| Week 4 | Testing / Bug Fixes / Deployment |

## Development Policy

- 必要な機能に絞り、短期間で完成させる。
- 写真やメッセージを主役にしたUIを設計する。
- 表示速度とページ遷移の滑らかさを重視する。
- 不必要なデータベースや認証基盤を導入しない。
- PCとスマートフォンの両方で快適に利用できるようにする。

## Out of Scope

以下の機能は本プロジェクトでは実装しません。

- PDF Export
- User-generated Photo Upload
- User-generated Messages
- Likes / Comments
- Chat
- Notifications
- AI Features
- Admin Dashboard
- Database-based Content Management

## License

本プロジェクトは個人制作の記念アルバムです。写真・メッセージなどの掲載コンテンツの無断転載・再利用はご遠慮ください。
