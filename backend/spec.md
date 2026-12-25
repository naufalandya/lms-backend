# 🎓 Enterprise LMS — Full System API Specification
> Industry-Grade Learning Management System | Full RBAC | Complete Feature Set

---

## Table of Contents

1. [System Overview](#system-overview)
2. [Architecture & Tech Stack](#architecture)
3. [RBAC — Roles & Permissions](#rbac)
4. [Package & Subscription Model](#packages)
5. [Authentication & Authorization](#auth)
6. [User Management](#users)
7. [Package Management](#package-management)
8. [Course & Subject Management](#courses)
9. [Topic & Material Management](#topics)
10. [Video Management](#videos)
11. [Photo & Media Management](#media)
12. [Quiz & Assessment](#quiz)
13. [Assignment Management](#assignments)
14. [Progress Tracking](#progress)
15. [Scoring & Grading](#scoring)
16. [Leaderboard](#leaderboard)
17. [Certificate Management](#certificates)
18. [Comment & Discussion](#comments)
19. [Like & Reaction](#likes)
20. [Notification System](#notifications)
21. [Analytics & Reporting](#analytics)
22. [Dashboard](#dashboard)
23. [Search & Discovery](#search)
24. [Content Moderation](#moderation)
25. [Admin Panel APIs](#admin)
26. [Webhook & Integration](#webhooks)
27. [Error Reference](#errors)
28. [Data Models (Full Schema)](#models)

---

## 1. System Overview <a name="system-overview"></a>

### Core Entities

```
User (multi-role)
  └── RBAC Role
  └── Package Subscription
  └── Enrollments → Courses
        └── Subjects
              └── Topics
                    └── Materials (Video / Article / PDF / Image)
                    └── Quizzes
                    └── Assignments
  └── Progress
  └── Score / Grade
  └── Certificate
  └── Comments
  └── Notifications
```

### Role Hierarchy

```
SuperAdmin
  └── Admin
        └── Instructor
              └── Moderator
        └── Customer (Student)
              └── Package: FREE | BASIC | PRO | ENTERPRISE
```

---

## 2. Architecture & Tech Stack <a name="architecture"></a>

### Recommended Stack

| Layer | Technology |
|---|---|
| Backend | Go (Fiber/Gin) or Node.js (Fastify) |
| Database | PostgreSQL (primary) |
| Cache | Redis |
| Search | Elasticsearch |
| File Storage | S3 / GCS / MinIO |
| Video CDN | Cloudflare Stream / Mux / Bunny.net |
| Queue | RabbitMQ / Kafka |
| Auth | JWT (access + refresh) |
| API Style | REST + optional gRPC for internals |

### Base URL

```
Production:  https://api.lms.yourdomain.com/v1
Staging:     https://api-staging.lms.yourdomain.com/v1
```

### Request Headers (all authenticated endpoints)

```http
Authorization: Bearer <access_token>
Content-Type: application/json
X-Request-ID: <uuid>
X-Client-Version: 1.0.0
Accept-Language: en | id
```

---

## 3. RBAC — Roles & Permissions <a name="rbac"></a>

### Roles

| Role ID | Role Name | Description |
|---|---|---|
| `super_admin` | Super Admin | Full system access, can create admins |
| `admin` | Admin | Content management, user monitoring, analytics |
| `instructor` | Instructor | Create/manage own courses, grade students |
| `moderator` | Moderator | Review comments, flag content |
| `student` | Student/Customer | Consume content based on package |

### Permission Matrix

| Permission | SuperAdmin | Admin | Instructor | Moderator | Student |
|---|---|---|---|---|---|
| `user:create` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `user:read_all` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `user:update_role` | ✅ | ❌ | ❌ | ❌ | ❌ |
| `user:delete` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `course:create` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `course:publish` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `course:read` | ✅ | ✅ | ✅ | ✅ | ✅* |
| `course:update_any` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `course:update_own` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `course:delete` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `material:upload` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `material:read` | ✅ | ✅ | ✅ | ✅ | ✅* |
| `quiz:create` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `quiz:attempt` | ❌ | ❌ | ❌ | ❌ | ✅* |
| `grade:read_own` | ✅ | ✅ | ✅ | ✅ | ✅ |
| `grade:read_all` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `grade:update` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `comment:create` | ✅ | ✅ | ✅ | ✅ | ✅ |
| `comment:delete_any` | ✅ | ✅ | ❌ | ✅ | ❌ |
| `comment:delete_own` | ✅ | ✅ | ✅ | ✅ | ✅ |
| `analytics:read` | ✅ | ✅ | ✅** | ❌ | ❌ |
| `package:manage` | ✅ | ✅ | ❌ | ❌ | ❌ |
| `package:subscribe` | ❌ | ❌ | ❌ | ❌ | ✅ |
| `certificate:issue` | ✅ | ✅ | ✅ | ❌ | ❌ |
| `certificate:view_own` | ✅ | ✅ | ✅ | ✅ | ✅ |
| `notification:broadcast` | ✅ | ✅ | ✅** | ❌ | ❌ |
| `moderation:review` | ✅ | ✅ | ❌ | ✅ | ❌ |

> `*` = Restricted by package tier  
> `**` = Scoped to own courses/students only

### Package Feature Access Matrix

| Feature | FREE | BASIC | PRO | ENTERPRISE |
|---|---|---|---|---|
| Course Access | 2 courses max | 10 courses max | Unlimited | Unlimited |
| Video Playback | 480p only | 720p | 1080p | 4K |
| Download Materials | ❌ | PDF only | ✅ | ✅ |
| Certificate | ❌ | ❌ | ✅ | ✅ |
| Quiz Attempts | 1 per quiz | 3 per quiz | Unlimited | Unlimited |
| Progress Analytics | Basic | Standard | Full | Full + Export |
| AI Recommendations | ❌ | ❌ | ✅ | ✅ |
| Offline Access | ❌ | ❌ | ❌ | ✅ |
| Priority Support | ❌ | ❌ | ✅ | ✅ |
| Custom Branding | ❌ | ❌ | ❌ | ✅ |
| Team/Group Feature | ❌ | ❌ | ❌ | ✅ |
| API Access | ❌ | ❌ | ❌ | ✅ |

---

## 4. Package & Subscription Model <a name="packages"></a>

### Package Tiers

```json
{
  "packages": [
    {
      "id": "free",
      "name": "Free",
      "price_monthly": 0,
      "price_yearly": 0,
      "currency": "IDR",
      "max_courses": 2,
      "max_storage_mb": 0,
      "features": ["basic_video", "basic_quiz", "basic_progress"]
    },
    {
      "id": "basic",
      "name": "Basic",
      "price_monthly": 99000,
      "price_yearly": 999000,
      "currency": "IDR",
      "max_courses": 10,
      "max_storage_mb": 1024,
      "features": ["hd_video", "quiz_3_attempts", "pdf_download", "progress_standard"]
    },
    {
      "id": "pro",
      "name": "Pro",
      "price_monthly": 299000,
      "price_yearly": 2990000,
      "currency": "IDR",
      "max_courses": -1,
      "max_storage_mb": 10240,
      "features": ["fullhd_video", "unlimited_quiz", "all_download", "certificate", "ai_recommendation", "full_analytics"]
    },
    {
      "id": "enterprise",
      "name": "Enterprise",
      "price_monthly": null,
      "price_yearly": null,
      "currency": "IDR",
      "max_courses": -1,
      "max_storage_mb": -1,
      "features": ["4k_video", "offline", "api_access", "team_management", "custom_branding", "sso", "dedicated_support"]
    }
  ]
}
```

---

## 5. Authentication & Authorization <a name="auth"></a>

### 5.1 Register

```
POST /auth/register
```

**Request:**
```json
{
  "name": "Naufal Rizky",
  "email": "naufal@example.com",
  "password": "SecurePass123!",
  "phone": "+6281234567890",
  "role": "student",
  "referral_code": "REF123"
}
```

**Response 201:**
```json
{
  "success": true,
  "message": "Registration successful. Please verify your email.",
  "data": {
    "user_id": "usr_01HZK1X2Y3Z",
    "email": "naufal@example.com",
    "name": "Naufal Rizky",
    "role": "student",
    "email_verified": false,
    "created_at": "2025-04-17T10:00:00Z"
  }
}
```

---

### 5.2 Email Verification

```
POST /auth/verify-email
```

**Request:**
```json
{
  "token": "email_verify_token_here"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Email verified successfully.",
  "data": {
    "user_id": "usr_01HZK1X2Y3Z",
    "email_verified": true
  }
}
```

---

### 5.3 Login

```
POST /auth/login
```

**Request:**
```json
{
  "email": "naufal@example.com",
  "password": "SecurePass123!",
  "device_info": {
    "device_id": "device_uuid",
    "platform": "web | ios | android",
    "user_agent": "Mozilla/5.0..."
  }
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "rt_01HZK...",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": {
      "id": "usr_01HZK1X2Y3Z",
      "name": "Naufal Rizky",
      "email": "naufal@example.com",
      "avatar_url": "https://cdn.lms.com/avatars/naufal.jpg",
      "role": "student",
      "package": {
        "id": "pro",
        "name": "Pro",
        "expires_at": "2026-04-17T00:00:00Z"
      },
      "permissions": [
        "course:read",
        "quiz:attempt",
        "comment:create",
        "grade:read_own",
        "certificate:view_own"
      ]
    }
  }
}
```

---

### 5.4 Refresh Token

```
POST /auth/refresh
```

**Request:**
```json
{
  "refresh_token": "rt_01HZK..."
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 3600
  }
}
```

---

### 5.5 Logout

```
POST /auth/logout
```

**Request:**
```json
{
  "refresh_token": "rt_01HZK..."
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Logged out successfully."
}
```

---

### 5.6 Forgot Password

```
POST /auth/forgot-password
```

**Request:**
```json
{
  "email": "naufal@example.com"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Password reset email sent."
}
```

---

### 5.7 Reset Password

```
POST /auth/reset-password
```

**Request:**
```json
{
  "token": "reset_token_here",
  "new_password": "NewSecurePass456!",
  "confirm_password": "NewSecurePass456!"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Password reset successful."
}
```

---

### 5.8 Change Password

```
PUT /auth/change-password
```
> Requires auth

**Request:**
```json
{
  "current_password": "OldPass123!",
  "new_password": "NewPass456!",
  "confirm_password": "NewPass456!"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Password changed successfully."
}
```

---

### 5.9 SSO — OAuth2 (Google, GitHub)

```
GET /auth/oauth/{provider}
POST /auth/oauth/{provider}/callback
```

Providers: `google` | `github` | `microsoft`

**Callback Response 200:**
```json
{
  "success": true,
  "data": {
    "access_token": "...",
    "refresh_token": "...",
    "is_new_user": true,
    "user": { ... }
  }
}
```

---

### 5.10 Active Sessions

```
GET /auth/sessions
DELETE /auth/sessions/{session_id}
DELETE /auth/sessions/all
```

**Response 200 (GET):**
```json
{
  "success": true,
  "data": [
    {
      "session_id": "sess_abc123",
      "device": "Chrome on MacOS",
      "ip": "180.244.x.x",
      "location": "Jakarta, ID",
      "created_at": "2025-04-10T08:00:00Z",
      "last_active_at": "2025-04-17T09:00:00Z",
      "is_current": true
    }
  ]
}
```

---

## 6. User Management <a name="users"></a>

### 6.1 Get My Profile

```
GET /users/me
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "usr_01HZK1X2Y3Z",
    "name": "Naufal Rizky",
    "email": "naufal@example.com",
    "phone": "+6281234567890",
    "avatar_url": "https://cdn.lms.com/avatars/naufal.jpg",
    "bio": "Passionate learner",
    "role": "student",
    "level": {
      "current": 5,
      "name": "Advanced Learner",
      "xp_current": 4200,
      "xp_next_level": 5000,
      "badge_url": "https://cdn.lms.com/badges/level5.png"
    },
    "package": {
      "id": "pro",
      "name": "Pro",
      "started_at": "2025-01-01T00:00:00Z",
      "expires_at": "2026-01-01T00:00:00Z",
      "auto_renew": true
    },
    "stats": {
      "courses_enrolled": 12,
      "courses_completed": 7,
      "total_watch_time_minutes": 3420,
      "quizzes_taken": 25,
      "avg_score": 88.5,
      "certificates_earned": 5,
      "streak_days": 14
    },
    "preferences": {
      "language": "id",
      "notification_email": true,
      "notification_push": true,
      "playback_speed": 1.5
    },
    "created_at": "2024-01-15T00:00:00Z",
    "last_login_at": "2025-04-17T09:00:00Z"
  }
}
```

---

### 6.2 Update My Profile

```
PUT /users/me
```

**Request:**
```json
{
  "name": "Naufal Rizky Updated",
  "phone": "+6281234567890",
  "bio": "Full-stack developer & learner",
  "preferences": {
    "language": "en",
    "notification_email": false,
    "playback_speed": 1.25
  }
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Profile updated.",
  "data": { ...updated user object }
}
```

---

### 6.3 Upload Avatar

```
POST /users/me/avatar
Content-Type: multipart/form-data
```

**Request:**
```
file: <image file, max 5MB, jpg|png|webp>
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "avatar_url": "https://cdn.lms.com/avatars/usr_01HZK1X2Y3Z_1713345600.jpg"
  }
}
```

---

### 6.4 Get User by ID (Admin/Instructor)

```
GET /users/{user_id}
```
> Requires: `user:read_all`

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "usr_abc",
    "name": "...",
    "email": "...",
    "role": "student",
    "package": { ... },
    "is_active": true,
    "is_banned": false,
    "ban_reason": null,
    "stats": { ... },
    "enrollments": [ ... ],
    "created_at": "..."
  }
}
```

---

### 6.5 List All Users (Admin)

```
GET /users
```
> Requires: `user:read_all`

**Query Params:**
```
page=1
per_page=20
search=naufal
role=student|instructor|admin|moderator
package=free|basic|pro|enterprise
is_active=true|false
is_banned=false
sort_by=created_at|name|last_login_at
sort_dir=asc|desc
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [ ...array of user objects ],
    "pagination": {
      "page": 1,
      "per_page": 20,
      "total": 1540,
      "total_pages": 77
    }
  }
}
```

---

### 6.6 Create User (Admin)

```
POST /users
```
> Requires: `user:create`

**Request:**
```json
{
  "name": "Budi Santoso",
  "email": "budi@example.com",
  "password": "TempPass123!",
  "role": "instructor",
  "package_id": "pro",
  "send_welcome_email": true
}
```

**Response 201:**
```json
{
  "success": true,
  "data": { ...user object }
}
```

---

### 6.7 Update User (Admin)

```
PUT /users/{user_id}
```
> Requires: `user:read_all`

**Request:**
```json
{
  "role": "moderator",
  "is_active": true,
  "package_id": "pro"
}
```

---

### 6.8 Ban / Unban User

```
POST /users/{user_id}/ban
POST /users/{user_id}/unban
```
> Requires: `user:read_all`

**Ban Request:**
```json
{
  "reason": "Violation of terms of service",
  "duration_days": 30,
  "notify_user": true
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "User banned until 2025-05-17."
}
```

---

### 6.9 Delete User (Admin)

```
DELETE /users/{user_id}
```
> Requires: `user:delete`

**Request:**
```json
{
  "reason": "Account deletion requested by user",
  "anonymize_data": true
}
```

---

### 6.10 User Activity Log (Admin)

```
GET /users/{user_id}/activity
```

**Query Params:**
```
page=1
per_page=50
action_type=login|video_watch|quiz_attempt|enrollment
from=2025-01-01
to=2025-04-17
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "act_abc",
        "action": "video_watch",
        "metadata": {
          "video_id": "vid_xyz",
          "video_title": "Intro to Go",
          "watch_duration_seconds": 1234,
          "completion_percent": 78
        },
        "ip": "180.244.x.x",
        "timestamp": "2025-04-17T09:30:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 6.11 Bulk User Actions (Admin)

```
POST /users/bulk
```

**Request:**
```json
{
  "action": "ban | unban | delete | change_package | send_notification",
  "user_ids": ["usr_1", "usr_2", "usr_3"],
  "payload": {
    "package_id": "pro",
    "reason": "Promotional upgrade"
  }
}
```

---

## 7. Package Management <a name="package-management"></a>

### 7.1 List Packages (Public)

```
GET /packages
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "pro",
      "name": "Pro",
      "description": "For serious learners",
      "price_monthly": 299000,
      "price_yearly": 2990000,
      "currency": "IDR",
      "discount_yearly_percent": 17,
      "is_popular": true,
      "features": [
        { "key": "unlimited_courses", "label": "Unlimited Courses", "included": true },
        { "key": "certificate", "label": "Certificate of Completion", "included": true },
        { "key": "download", "label": "Download All Materials", "included": true },
        { "key": "offline", "label": "Offline Access", "included": false }
      ],
      "limits": {
        "max_courses": -1,
        "max_quiz_attempts": -1,
        "video_quality": "1080p",
        "storage_mb": 10240
      }
    }
  ]
}
```

---

### 7.2 Get Package Detail

```
GET /packages/{package_id}
```

---

### 7.3 Subscribe to Package

```
POST /packages/{package_id}/subscribe
```

**Request:**
```json
{
  "billing_cycle": "monthly | yearly",
  "payment_method": "credit_card | bank_transfer | e_wallet",
  "payment_provider": "xendit | stripe | midtrans",
  "coupon_code": "PROMO50"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "subscription_id": "sub_abc123",
    "package_id": "pro",
    "billing_cycle": "yearly",
    "amount": 2990000,
    "discount_amount": 0,
    "final_amount": 2990000,
    "currency": "IDR",
    "payment_url": "https://checkout.xendit.co/...",
    "expires_at": "2026-04-17T00:00:00Z",
    "status": "pending_payment"
  }
}
```

---

### 7.4 My Subscription

```
GET /packages/my-subscription
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "subscription_id": "sub_abc123",
    "package": { ... },
    "billing_cycle": "yearly",
    "status": "active",
    "started_at": "2025-04-17T00:00:00Z",
    "expires_at": "2026-04-17T00:00:00Z",
    "auto_renew": true,
    "next_billing_date": "2026-04-17T00:00:00Z",
    "next_billing_amount": 2990000,
    "invoices": [
      {
        "invoice_id": "inv_001",
        "amount": 2990000,
        "status": "paid",
        "paid_at": "2025-04-17T10:00:00Z",
        "pdf_url": "https://cdn.lms.com/invoices/inv_001.pdf"
      }
    ]
  }
}
```

---

### 7.5 Cancel Subscription

```
POST /packages/my-subscription/cancel
```

**Request:**
```json
{
  "reason": "no_longer_needed | too_expensive | switching_platform | other",
  "reason_text": "Optional custom reason",
  "cancel_immediately": false
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Subscription will cancel at end of billing period.",
  "data": {
    "access_until": "2026-04-17T00:00:00Z"
  }
}
```

---

### 7.6 Create / Update Package (Admin)

```
POST /admin/packages
PUT /admin/packages/{package_id}
DELETE /admin/packages/{package_id}
```

**Request:**
```json
{
  "name": "Pro Plus",
  "description": "Everything in Pro + dedicated support",
  "price_monthly": 499000,
  "price_yearly": 4990000,
  "currency": "IDR",
  "is_active": true,
  "is_popular": false,
  "sort_order": 3,
  "features": ["unlimited_courses", "certificate", "download", "offline", "ai"],
  "limits": {
    "max_courses": -1,
    "max_quiz_attempts": -1,
    "video_quality": "4k",
    "storage_mb": -1
  }
}
```

---

### 7.7 Coupon Management (Admin)

```
GET    /admin/coupons
POST   /admin/coupons
PUT    /admin/coupons/{coupon_id}
DELETE /admin/coupons/{coupon_id}
```

**Create Coupon Request:**
```json
{
  "code": "RAMADAN50",
  "type": "percentage | fixed",
  "value": 50,
  "max_uses": 100,
  "valid_from": "2025-03-01T00:00:00Z",
  "valid_until": "2025-04-30T00:00:00Z",
  "applicable_packages": ["pro", "enterprise"],
  "min_purchase_amount": 0,
  "is_active": true
}
```

---

## 8. Course & Subject Management <a name="courses"></a>

### Course Structure

```
Course
  ├── Category
  ├── Level (beginner | intermediate | advanced | all)
  ├── Subjects (ordered)
  │     └── Topics (ordered)
  │           └── Materials (video | article | pdf | image | audio)
  │           └── Quizzes
  │           └── Assignments
  └── Final Exam (optional)
  └── Certificate (on completion)
```

---

### 8.1 List Courses (Public / Student)

```
GET /courses
```

**Query Params:**
```
page=1
per_page=20
search=golang
category_id=cat_abc
level=beginner|intermediate|advanced
language=id|en
is_free=true|false
sort_by=newest|popular|rating|price
instructor_id=usr_abc
tag=go,backend,microservice
min_rating=4.0
duration_min=60
duration_max=600
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "crs_01HZK",
        "title": "Mastering Go Microservices",
        "slug": "mastering-go-microservices",
        "description": "From zero to production-ready microservices with Go.",
        "short_description": "Build scalable microservices with Go",
        "thumbnail_url": "https://cdn.lms.com/courses/thumb_01HZK.jpg",
        "preview_video_url": "https://stream.lms.com/preview/crs_01HZK",
        "category": { "id": "cat_backend", "name": "Backend Development" },
        "level": "intermediate",
        "language": "id",
        "tags": ["go", "microservices", "grpc"],
        "instructor": {
          "id": "usr_instructor",
          "name": "Andi Wijaya",
          "avatar_url": "...",
          "title": "Senior Backend Engineer"
        },
        "stats": {
          "total_subjects": 8,
          "total_topics": 64,
          "total_duration_minutes": 480,
          "total_students": 3420,
          "rating_avg": 4.8,
          "rating_count": 892
        },
        "pricing": {
          "is_free": false,
          "required_packages": ["basic", "pro", "enterprise"]
        },
        "is_published": true,
        "is_featured": true,
        "is_bestseller": true,
        "published_at": "2025-01-15T00:00:00Z",
        "updated_at": "2025-04-01T00:00:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 8.2 Get Course Detail

```
GET /courses/{course_id}
GET /courses/slug/{slug}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "crs_01HZK",
    "title": "Mastering Go Microservices",
    "slug": "mastering-go-microservices",
    "description": "Full markdown description...",
    "short_description": "...",
    "thumbnail_url": "...",
    "preview_video_url": "...",
    "category": { ... },
    "subcategory": { ... },
    "level": "intermediate",
    "language": "id",
    "tags": ["go", "microservices", "grpc"],
    "instructor": {
      "id": "usr_instructor",
      "name": "Andi Wijaya",
      "avatar_url": "...",
      "title": "Senior Backend Engineer",
      "bio": "10 years building scalable systems",
      "total_courses": 5,
      "total_students": 12000,
      "rating_avg": 4.9
    },
    "what_you_will_learn": [
      "Build gRPC services",
      "Implement JWT authentication",
      "Deploy to Kubernetes"
    ],
    "requirements": [
      "Basic Go knowledge",
      "Understanding of REST APIs"
    ],
    "target_audience": ["Backend developers", "DevOps engineers"],
    "subjects": [
      {
        "id": "subj_001",
        "title": "Introduction to Microservices",
        "order": 1,
        "total_topics": 5,
        "total_duration_minutes": 45,
        "is_free_preview": true,
        "topics": [
          {
            "id": "topic_001",
            "title": "What are Microservices?",
            "order": 1,
            "duration_minutes": 12,
            "material_type": "video",
            "is_free_preview": true,
            "is_locked": false
          }
        ]
      }
    ],
    "stats": {
      "total_subjects": 8,
      "total_topics": 64,
      "total_duration_minutes": 480,
      "total_students": 3420,
      "total_quizzes": 12,
      "total_assignments": 4,
      "rating_avg": 4.8,
      "rating_count": 892,
      "completion_rate": 72.4
    },
    "pricing": {
      "is_free": false,
      "required_packages": ["basic", "pro", "enterprise"]
    },
    "certificate_available": true,
    "is_enrolled": true,
    "enrollment": {
      "enrolled_at": "2025-02-01T00:00:00Z",
      "progress_percent": 45,
      "last_accessed_at": "2025-04-16T20:00:00Z"
    },
    "is_published": true,
    "published_at": "2025-01-15T00:00:00Z",
    "updated_at": "2025-04-01T00:00:00Z"
  }
}
```

---

### 8.3 Create Course (Instructor / Admin)

```
POST /courses
```
> Requires: `course:create`

**Request:**
```json
{
  "title": "Mastering Go Microservices",
  "description": "Full markdown description...",
  "short_description": "Build scalable microservices with Go",
  "category_id": "cat_backend",
  "subcategory_id": "subcat_go",
  "level": "intermediate",
  "language": "id",
  "tags": ["go", "microservices", "grpc"],
  "what_you_will_learn": ["Build gRPC services", "Deploy to Kubernetes"],
  "requirements": ["Basic Go knowledge"],
  "target_audience": ["Backend developers"],
  "required_packages": ["basic", "pro", "enterprise"],
  "is_free": false,
  "certificate_available": true
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "crs_01HZK",
    "title": "Mastering Go Microservices",
    "slug": "mastering-go-microservices",
    "status": "draft",
    ...
  }
}
```

---

### 8.4 Update Course

```
PUT /courses/{course_id}
```
> Requires: `course:update_own` or `course:update_any`

**Request:** (partial update, same fields as create)

---

### 8.5 Upload Course Thumbnail

```
POST /courses/{course_id}/thumbnail
Content-Type: multipart/form-data
```

**Request:**
```
file: <image, max 2MB, jpg|png|webp>
```

---

### 8.6 Publish / Unpublish Course

```
POST /courses/{course_id}/publish
POST /courses/{course_id}/unpublish
```
> Requires: `course:publish`

**Publish Response 200:**
```json
{
  "success": true,
  "message": "Course published successfully.",
  "data": {
    "published_at": "2025-04-17T10:00:00Z"
  }
}
```

---

### 8.7 Delete Course

```
DELETE /courses/{course_id}
```
> Requires: `course:delete`

---

### 8.8 Enroll in Course (Student)

```
POST /courses/{course_id}/enroll
```

**Response 200:**
```json
{
  "success": true,
  "message": "Enrolled successfully.",
  "data": {
    "enrollment_id": "enr_abc123",
    "course_id": "crs_01HZK",
    "enrolled_at": "2025-04-17T10:00:00Z",
    "access_until": null
  }
}
```

**Error 403 (package restriction):**
```json
{
  "success": false,
  "error": {
    "code": "PACKAGE_REQUIRED",
    "message": "This course requires a Basic package or higher.",
    "required_packages": ["basic", "pro", "enterprise"],
    "upgrade_url": "https://lms.com/upgrade"
  }
}
```

---

### 8.9 Unenroll from Course

```
DELETE /courses/{course_id}/enroll
```

---

### 8.10 My Enrollments

```
GET /courses/my-enrollments
```

**Query Params:**
```
status=active|completed|paused
sort_by=enrolled_at|last_accessed|progress
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "enrollment_id": "enr_abc",
        "course": {
          "id": "crs_01HZK",
          "title": "...",
          "thumbnail_url": "...",
          "instructor": { ... }
        },
        "progress_percent": 45,
        "last_accessed_topic": {
          "id": "topic_abc",
          "title": "gRPC Setup",
          "subject_title": "Service Communication"
        },
        "enrolled_at": "2025-02-01T00:00:00Z",
        "last_accessed_at": "2025-04-16T20:00:00Z",
        "completed_at": null,
        "certificate_id": null
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 8.11 Course Students (Instructor / Admin)

```
GET /courses/{course_id}/students
```

**Query Params:**
```
page=1
per_page=20
search=naufal
progress_min=0
progress_max=100
has_completed=true|false
sort_by=enrolled_at|progress|last_active
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "user": {
          "id": "usr_abc",
          "name": "Naufal Rizky",
          "email": "naufal@example.com",
          "avatar_url": "..."
        },
        "enrollment": {
          "enrolled_at": "2025-02-01T00:00:00Z",
          "progress_percent": 45,
          "last_accessed_at": "2025-04-16T20:00:00Z",
          "completed_at": null
        },
        "stats": {
          "topics_completed": 29,
          "quizzes_taken": 8,
          "avg_quiz_score": 87.5,
          "watch_time_minutes": 210,
          "assignments_submitted": 2
        }
      }
    ],
    "summary": {
      "total_students": 3420,
      "avg_progress": 52.3,
      "completion_rate": 28.4
    },
    "pagination": { ... }
  }
}
```

---

### 8.12 Course Rating & Review

```
POST   /courses/{course_id}/reviews
GET    /courses/{course_id}/reviews
PUT    /courses/{course_id}/reviews/{review_id}
DELETE /courses/{course_id}/reviews/{review_id}
```

**Create Review Request:**
```json
{
  "rating": 5,
  "title": "Best Go course out there",
  "body": "Extremely detailed and practical. Real-world examples are gold.",
  "pros": ["Detailed", "Real examples", "Great pacing"],
  "cons": ["Could use more exercises"]
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "rev_abc",
    "rating": 5,
    "title": "Best Go course out there",
    "body": "...",
    "user": { "id": "...", "name": "Naufal Rizky", "avatar_url": "..." },
    "is_verified_purchase": true,
    "helpful_count": 0,
    "created_at": "2025-04-17T10:00:00Z"
  }
}
```

**List Reviews Query Params:**
```
page=1
per_page=10
rating=5
sort_by=newest|highest_rating|most_helpful
```

---

### 8.13 Mark Review as Helpful

```
POST /courses/{course_id}/reviews/{review_id}/helpful
DELETE /courses/{course_id}/reviews/{review_id}/helpful
```

---

### 8.14 Course Categories

```
GET    /categories
POST   /admin/categories
PUT    /admin/categories/{category_id}
DELETE /admin/categories/{category_id}
```

**Category Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "cat_backend",
      "name": "Backend Development",
      "slug": "backend-development",
      "icon_url": "...",
      "description": "...",
      "sort_order": 1,
      "total_courses": 42,
      "subcategories": [
        { "id": "subcat_go", "name": "Go", "total_courses": 8 },
        { "id": "subcat_nodejs", "name": "Node.js", "total_courses": 15 }
      ]
    }
  ]
}
```

---

## 9. Topic & Material Management <a name="topics"></a>

### 9.1 Subject CRUD

```
POST   /courses/{course_id}/subjects
GET    /courses/{course_id}/subjects
PUT    /courses/{course_id}/subjects/{subject_id}
DELETE /courses/{course_id}/subjects/{subject_id}
```

**Create Subject Request:**
```json
{
  "title": "Introduction to Microservices",
  "description": "Overview of the microservices architecture pattern",
  "order": 1,
  "is_free_preview": true
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "subj_001",
    "title": "Introduction to Microservices",
    "order": 1,
    "is_free_preview": true,
    "total_topics": 0,
    "created_at": "..."
  }
}
```

---

### 9.2 Reorder Subjects

```
PUT /courses/{course_id}/subjects/reorder
```

**Request:**
```json
{
  "order": [
    { "id": "subj_003", "order": 1 },
    { "id": "subj_001", "order": 2 },
    { "id": "subj_002", "order": 3 }
  ]
}
```

---

### 9.3 Topic CRUD

```
POST   /subjects/{subject_id}/topics
GET    /subjects/{subject_id}/topics
GET    /topics/{topic_id}
PUT    /topics/{topic_id}
DELETE /topics/{topic_id}
```

**Create Topic Request:**
```json
{
  "title": "What are Microservices?",
  "description": "Understanding the fundamentals",
  "order": 1,
  "material_type": "video | article | pdf | image | audio | mixed",
  "is_free_preview": true,
  "is_mandatory": true,
  "estimated_duration_minutes": 15
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "topic_001",
    "subject_id": "subj_001",
    "title": "What are Microservices?",
    "order": 1,
    "material_type": "video",
    "is_free_preview": true,
    "is_mandatory": true,
    "estimated_duration_minutes": 15,
    "materials": [],
    "quiz_count": 0,
    "created_at": "..."
  }
}
```

---

### 9.4 Get Topic with Materials (Student)

```
GET /topics/{topic_id}/content
```
> Verifies enrollment + package access

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "topic_001",
    "title": "What are Microservices?",
    "description": "...",
    "subject": {
      "id": "subj_001",
      "title": "Introduction",
      "course_id": "crs_01HZK"
    },
    "materials": [
      {
        "id": "mat_v001",
        "type": "video",
        "order": 1,
        "video": {
          "id": "vid_abc",
          "title": "What are Microservices?",
          "duration_seconds": 720,
          "qualities": {
            "480p": "https://stream.lms.com/vid_abc/480p.m3u8",
            "720p": "https://stream.lms.com/vid_abc/720p.m3u8",
            "1080p": "https://stream.lms.com/vid_abc/1080p.m3u8"
          },
          "thumbnail_url": "...",
          "subtitles": [
            { "lang": "id", "url": "https://cdn.lms.com/subs/vid_abc_id.vtt" },
            { "lang": "en", "url": "https://cdn.lms.com/subs/vid_abc_en.vtt" }
          ],
          "has_transcript": true,
          "allowed_qualities": ["480p", "720p", "1080p"]
        }
      },
      {
        "id": "mat_a001",
        "type": "article",
        "order": 2,
        "article": {
          "content": "## Introduction\nMarkdown content here...",
          "reading_time_minutes": 8
        }
      },
      {
        "id": "mat_p001",
        "type": "pdf",
        "order": 3,
        "pdf": {
          "title": "Microservices Cheatsheet",
          "url": "https://cdn.lms.com/pdfs/cheatsheet.pdf",
          "size_bytes": 512000,
          "pages": 12,
          "is_downloadable": true
        }
      }
    ],
    "quizzes": [
      {
        "id": "quiz_001",
        "title": "Topic Quiz",
        "question_count": 5,
        "time_limit_minutes": 10,
        "passing_score": 70,
        "max_attempts": -1,
        "my_best_score": 85,
        "attempts_used": 2
      }
    ],
    "progress": {
      "is_completed": false,
      "video_watch_percent": 45,
      "article_read": false,
      "quiz_passed": false
    },
    "navigation": {
      "prev_topic": { "id": "topic_000", "title": "Course Intro" },
      "next_topic": { "id": "topic_002", "title": "Monolith vs Microservices" }
    }
  }
}
```

---

### 9.5 Reorder Topics

```
PUT /subjects/{subject_id}/topics/reorder
```

**Request:**
```json
{
  "order": [
    { "id": "topic_003", "order": 1 },
    { "id": "topic_001", "order": 2 },
    { "id": "topic_002", "order": 3 }
  ]
}
```

---

## 10. Video Management <a name="videos"></a>

### 10.1 Upload Video

```
POST /videos/upload
Content-Type: multipart/form-data
```
> Requires: `material:upload`

For large files, use chunked upload.

**Request (multipart):**
```
file: <video file, mp4|mov|avi|webm, max 5GB>
topic_id: topic_001
title: What are Microservices?
description: Full video description
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "video_id": "vid_abc",
    "title": "What are Microservices?",
    "status": "processing",
    "original_url": "https://cdn.lms.com/raw/vid_abc.mp4",
    "processing_job_id": "job_xyz",
    "estimated_processing_time_seconds": 180
  }
}
```

---

### 10.2 Chunked Video Upload — Init

```
POST /videos/upload/init
```

**Request:**
```json
{
  "topic_id": "topic_001",
  "title": "What are Microservices?",
  "file_name": "intro-microservices.mp4",
  "file_size_bytes": 2147483648,
  "mime_type": "video/mp4",
  "total_chunks": 512
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "upload_id": "upl_abc",
    "chunk_size_bytes": 4194304,
    "upload_urls": {
      "1": "https://s3.../chunk-1?sig=...",
      "2": "https://s3.../chunk-2?sig=..."
    }
  }
}
```

---

### 10.3 Chunked Video Upload — Complete

```
POST /videos/upload/complete
```

**Request:**
```json
{
  "upload_id": "upl_abc",
  "parts": [
    { "part_number": 1, "etag": "abc123" },
    { "part_number": 2, "etag": "def456" }
  ]
}
```

---

### 10.4 Get Video Processing Status

```
GET /videos/{video_id}/status
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "video_id": "vid_abc",
    "status": "processing | ready | failed",
    "progress_percent": 75,
    "qualities_ready": ["480p", "720p"],
    "qualities_pending": ["1080p"],
    "estimated_completion_at": "2025-04-17T10:15:00Z",
    "error": null
  }
}
```

---

### 10.5 Get Video Detail

```
GET /videos/{video_id}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "vid_abc",
    "title": "What are Microservices?",
    "description": "...",
    "duration_seconds": 720,
    "file_size_bytes": 512000000,
    "status": "ready",
    "thumbnail_url": "https://cdn.lms.com/thumbs/vid_abc.jpg",
    "qualities": {
      "480p": { "url": "...", "bitrate": "800k", "size_bytes": 102400000 },
      "720p": { "url": "...", "bitrate": "2000k", "size_bytes": 256000000 },
      "1080p": { "url": "...", "bitrate": "4000k", "size_bytes": 512000000 }
    },
    "subtitles": [ ... ],
    "transcript": {
      "available": true,
      "url": "https://cdn.lms.com/transcripts/vid_abc.txt"
    },
    "chapters": [
      { "title": "Intro", "start_seconds": 0 },
      { "title": "Problem with Monolith", "start_seconds": 120 },
      { "title": "What is a Microservice", "start_seconds": 300 }
    ],
    "stats": {
      "total_views": 8432,
      "avg_watch_percent": 78.5,
      "completion_rate": 62.3
    },
    "created_at": "2025-01-15T00:00:00Z"
  }
}
```

---

### 10.6 Update Video

```
PUT /videos/{video_id}
```

**Request:**
```json
{
  "title": "Updated Title",
  "description": "Updated description",
  "chapters": [
    { "title": "Intro", "start_seconds": 0 },
    { "title": "Core Concepts", "start_seconds": 120 }
  ]
}
```

---

### 10.7 Delete Video

```
DELETE /videos/{video_id}
```

---

### 10.8 Upload Subtitle

```
POST /videos/{video_id}/subtitles
Content-Type: multipart/form-data
```

**Request:**
```
file: <.vtt or .srt file>
language: id | en | ar
```

---

### 10.9 Delete Subtitle

```
DELETE /videos/{video_id}/subtitles/{language}
```

---

### 10.10 Generate Transcript (AI)

```
POST /videos/{video_id}/transcript/generate
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "job_id": "job_transcript_xyz",
    "status": "queued",
    "estimated_time_seconds": 120
  }
}
```

---

### 10.11 Video Watch Session (Progress Tracking)

```
POST /videos/{video_id}/watch-session
PUT  /videos/{video_id}/watch-session/{session_id}
```

**Start Session Request:**
```json
{
  "topic_id": "topic_001",
  "quality": "720p",
  "device": "web"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "session_id": "ws_abc123",
    "started_at": "2025-04-17T10:00:00Z",
    "resume_position_seconds": 340
  }
}
```

**Update Session Request:**
```json
{
  "current_position_seconds": 480,
  "watched_segments": [
    { "start": 340, "end": 480 }
  ],
  "playback_speed": 1.5,
  "is_completed": false
}
```

---

### 10.12 Admin — Video Library

```
GET /admin/videos
```

**Query Params:**
```
page=1
per_page=20
status=processing|ready|failed
course_id=crs_abc
instructor_id=usr_abc
```

---

## 11. Photo & Media Management <a name="media"></a>

### 11.1 Upload Image/Media

```
POST /media/upload
Content-Type: multipart/form-data
```

**Request:**
```
file: <image, max 10MB, jpg|png|webp|gif>
type: course_thumbnail | topic_image | avatar | article_image | attachment
context_id: crs_abc (optional)
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "media_id": "med_abc",
    "type": "topic_image",
    "original_url": "https://cdn.lms.com/media/med_abc.jpg",
    "variants": {
      "thumbnail": "https://cdn.lms.com/media/med_abc_thumb.jpg",
      "medium": "https://cdn.lms.com/media/med_abc_md.jpg",
      "large": "https://cdn.lms.com/media/med_abc_lg.jpg"
    },
    "width": 1920,
    "height": 1080,
    "size_bytes": 524288,
    "mime_type": "image/jpeg",
    "created_at": "..."
  }
}
```

---

### 11.2 Upload Document (PDF / DOCX)

```
POST /media/upload/document
Content-Type: multipart/form-data
```

**Request:**
```
file: <pdf|docx|xlsx|pptx, max 50MB>
topic_id: topic_001
title: Microservices Cheatsheet
is_downloadable: true
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "media_id": "med_doc_abc",
    "title": "Microservices Cheatsheet",
    "type": "pdf",
    "url": "https://cdn.lms.com/docs/med_doc_abc.pdf",
    "size_bytes": 524288,
    "pages": 12,
    "is_downloadable": true,
    "created_at": "..."
  }
}
```

---

### 11.3 Media Library (Admin)

```
GET /admin/media
DELETE /admin/media/{media_id}
```

**Query Params:**
```
type=video|image|pdf|audio
uploader_id=usr_abc
course_id=crs_abc
from=2025-01-01
to=2025-04-17
page=1
per_page=20
```

---

### 11.4 Media Storage Stats (Admin)

```
GET /admin/media/storage-stats
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "total_storage_bytes": 549755813888,
    "used_storage_bytes": 214748364800,
    "usage_percent": 39.1,
    "breakdown": {
      "videos": 193273528320,
      "images": 10737418240,
      "documents": 10737418240
    },
    "total_files": 4823,
    "monthly_upload_bytes": 21474836480
  }
}
```

---

## 12. Quiz & Assessment <a name="quiz"></a>

### Quiz Structure

```
Quiz
  ├── Settings (time_limit, passing_score, shuffle, max_attempts)
  └── Questions (ordered)
        ├── Type: multiple_choice | multi_select | true_false | short_answer | essay | fill_blank | matching | ordering
        ├── Content (text, image, video snippet)
        └── Options (for MC/MS)
        └── Correct Answer(s)
        └── Explanation
        └── Points
        └── Difficulty: easy | medium | hard
```

---

### 12.1 Create Quiz

```
POST /topics/{topic_id}/quizzes
```
> Requires: `quiz:create`

**Request:**
```json
{
  "title": "Microservices Fundamentals Quiz",
  "description": "Test your understanding of microservices basics",
  "instructions": "Read each question carefully. You have 15 minutes.",
  "time_limit_minutes": 15,
  "passing_score": 70,
  "max_attempts": -1,
  "shuffle_questions": true,
  "shuffle_options": true,
  "show_correct_answers": "after_submission | after_passing | never",
  "show_explanations": true,
  "is_proctored": false,
  "allow_review": true,
  "required_to_advance": true
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "quiz_001",
    "topic_id": "topic_001",
    "title": "Microservices Fundamentals Quiz",
    "question_count": 0,
    "time_limit_minutes": 15,
    "passing_score": 70,
    "max_attempts": -1,
    "created_at": "..."
  }
}
```

---

### 12.2 Add Question

```
POST /quizzes/{quiz_id}/questions
```

**Multiple Choice Request:**
```json
{
  "type": "multiple_choice",
  "content": {
    "text": "Which of the following best describes a microservice?",
    "image_url": null
  },
  "options": [
    { "id": "a", "text": "A large monolithic application", "is_correct": false },
    { "id": "b", "text": "A small, independently deployable service", "is_correct": true },
    { "id": "c", "text": "A database management system", "is_correct": false },
    { "id": "d", "text": "A UI framework", "is_correct": false }
  ],
  "explanation": "Microservices are small, independently deployable units...",
  "points": 10,
  "difficulty": "easy",
  "order": 1,
  "tags": ["definition", "basics"],
  "time_limit_seconds": null
}
```

**Multi-Select Request:**
```json
{
  "type": "multi_select",
  "content": { "text": "Which are benefits of microservices? (Select all that apply)" },
  "options": [
    { "id": "a", "text": "Independent deployment", "is_correct": true },
    { "id": "b", "text": "Technology agnosticism", "is_correct": true },
    { "id": "c", "text": "Simpler codebase", "is_correct": false },
    { "id": "d", "text": "Fault isolation", "is_correct": true }
  ],
  "points": 15,
  "difficulty": "medium"
}
```

**True/False Request:**
```json
{
  "type": "true_false",
  "content": { "text": "A microservice should be responsible for a single bounded context." },
  "correct_answer": "true",
  "explanation": "Each microservice should own a single bounded context...",
  "points": 5,
  "difficulty": "easy"
}
```

**Short Answer Request:**
```json
{
  "type": "short_answer",
  "content": { "text": "What does the S in SOLID stand for?" },
  "correct_answers": ["Single Responsibility", "single responsibility principle", "SRP"],
  "case_sensitive": false,
  "points": 10,
  "difficulty": "medium"
}
```

**Essay Request:**
```json
{
  "type": "essay",
  "content": { "text": "Explain the trade-offs between microservices and monolithic architecture." },
  "min_words": 100,
  "max_words": 500,
  "grading_rubric": "Marks for: clear explanation (30%), examples (30%), trade-off analysis (40%)",
  "points": 50,
  "difficulty": "hard",
  "requires_manual_grading": true
}
```

**Fill in the Blank Request:**
```json
{
  "type": "fill_blank",
  "content": { "text": "The ___ pattern is used to prevent cascading failures in microservices." },
  "correct_answers": ["circuit breaker", "Circuit Breaker"],
  "points": 10
}
```

**Matching Request:**
```json
{
  "type": "matching",
  "content": { "text": "Match each pattern with its description." },
  "pairs": [
    { "left": "Saga Pattern", "right": "Managing distributed transactions" },
    { "left": "CQRS", "right": "Separating read and write models" },
    { "left": "Event Sourcing", "right": "Storing state as sequence of events" }
  ],
  "points": 15
}
```

**Response 201 (all question types):**
```json
{
  "success": true,
  "data": {
    "id": "q_abc",
    "quiz_id": "quiz_001",
    "type": "multiple_choice",
    "content": { ... },
    "order": 1,
    "points": 10,
    "difficulty": "easy",
    "created_at": "..."
  }
}
```

---

### 12.3 Update / Delete Question

```
PUT    /quizzes/{quiz_id}/questions/{question_id}
DELETE /quizzes/{quiz_id}/questions/{question_id}
```

---

### 12.4 Reorder Questions

```
PUT /quizzes/{quiz_id}/questions/reorder
```

**Request:**
```json
{
  "order": [
    { "id": "q_003", "order": 1 },
    { "id": "q_001", "order": 2 },
    { "id": "q_002", "order": 3 }
  ]
}
```

---

### 12.5 Bulk Import Questions (CSV/JSON)

```
POST /quizzes/{quiz_id}/questions/import
Content-Type: multipart/form-data
```

**Request:**
```
file: <csv or json file with questions>
format: csv | json
```

---

### 12.6 Start Quiz Attempt

```
POST /quizzes/{quiz_id}/attempts
```
> Verifies package limits (FREE: 1 attempt, BASIC: 3 attempts, PRO/ENT: unlimited)

**Response 200:**
```json
{
  "success": true,
  "data": {
    "attempt_id": "att_abc",
    "quiz_id": "quiz_001",
    "attempt_number": 2,
    "started_at": "2025-04-17T10:00:00Z",
    "expires_at": "2025-04-17T10:15:00Z",
    "time_limit_seconds": 900,
    "questions": [
      {
        "id": "q_abc",
        "order": 1,
        "type": "multiple_choice",
        "content": { "text": "Which best describes a microservice?" },
        "options": [
          { "id": "a", "text": "A large monolithic application" },
          { "id": "b", "text": "A small, independently deployable service" },
          { "id": "c", "text": "A database management system" },
          { "id": "d", "text": "A UI framework" }
        ],
        "points": 10,
        "time_limit_seconds": null
      }
    ],
    "total_questions": 10,
    "total_points": 100
  }
}
```

---

### 12.7 Submit Quiz Answer (per question)

```
POST /attempts/{attempt_id}/answers
```

**Request (MC):**
```json
{
  "question_id": "q_abc",
  "answer": { "selected_option": "b" },
  "time_spent_seconds": 30
}
```

**Request (Multi-Select):**
```json
{
  "question_id": "q_def",
  "answer": { "selected_options": ["a", "b", "d"] }
}
```

**Request (Essay):**
```json
{
  "question_id": "q_ghi",
  "answer": { "text": "Microservices offer independent deployment..." },
  "time_spent_seconds": 180
}
```

---

### 12.8 Submit Quiz Attempt (Finalize)

```
POST /attempts/{attempt_id}/submit
```

**Request:**
```json
{
  "time_spent_seconds": 543
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "attempt_id": "att_abc",
    "quiz_id": "quiz_001",
    "quiz_title": "Microservices Fundamentals Quiz",
    "attempt_number": 2,
    "status": "passed | failed",
    "score": 85,
    "max_score": 100,
    "percentage": 85,
    "passing_score": 70,
    "passed": true,
    "time_spent_seconds": 543,
    "submitted_at": "2025-04-17T10:09:03Z",
    "grading_status": "auto_graded | pending_manual",
    "results": [
      {
        "question_id": "q_abc",
        "question_text": "Which best describes a microservice?",
        "type": "multiple_choice",
        "your_answer": { "selected_option": "b" },
        "correct_answer": { "correct_option": "b" },
        "is_correct": true,
        "points_earned": 10,
        "max_points": 10,
        "explanation": "Microservices are small, independently deployable units...",
        "time_spent_seconds": 30
      }
    ],
    "breakdown": {
      "easy": { "correct": 4, "total": 4, "points": 20 },
      "medium": { "correct": 4, "total": 5, "points": 40 },
      "hard": { "correct": 2, "total": 3, "points": 25 }
    },
    "xp_earned": 85,
    "badges_earned": []
  }
}
```

---

### 12.9 Get Quiz Attempts History (Student)

```
GET /quizzes/{quiz_id}/my-attempts
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "quiz": {
      "id": "quiz_001",
      "title": "...",
      "passing_score": 70,
      "max_attempts": -1
    },
    "attempts": [
      {
        "attempt_id": "att_abc",
        "attempt_number": 1,
        "score": 60,
        "percentage": 60,
        "passed": false,
        "time_spent_seconds": 720,
        "submitted_at": "2025-03-10T09:00:00Z"
      },
      {
        "attempt_id": "att_def",
        "attempt_number": 2,
        "score": 85,
        "percentage": 85,
        "passed": true,
        "time_spent_seconds": 543,
        "submitted_at": "2025-04-17T10:09:03Z"
      }
    ],
    "best_score": 85,
    "attempts_used": 2,
    "attempts_remaining": -1
  }
}
```

---

### 12.10 Manual Grade Essay (Instructor)

```
PUT /attempts/{attempt_id}/answers/{answer_id}/grade
```
> Requires: `grade:update`

**Request:**
```json
{
  "points_awarded": 40,
  "max_points": 50,
  "feedback": "Good explanation of trade-offs. Could improve with more concrete examples.",
  "grade_note": "Strong conceptual understanding"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "answer_id": "ans_abc",
    "points_awarded": 40,
    "max_points": 50,
    "feedback": "Good explanation...",
    "graded_by": "Andi Wijaya",
    "graded_at": "2025-04-17T11:00:00Z"
  }
}
```

---

### 12.11 Quiz Analytics (Instructor)

```
GET /quizzes/{quiz_id}/analytics
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "quiz_id": "quiz_001",
    "total_attempts": 842,
    "unique_students": 654,
    "avg_score": 72.4,
    "avg_time_seconds": 634,
    "pass_rate": 68.5,
    "score_distribution": {
      "0-20": 12,
      "21-40": 34,
      "41-60": 89,
      "61-80": 312,
      "81-100": 395
    },
    "question_analytics": [
      {
        "question_id": "q_abc",
        "question_text": "...",
        "correct_rate": 91.2,
        "avg_time_seconds": 25,
        "most_chosen_wrong_option": "c",
        "discrimination_index": 0.45
      }
    ],
    "difficulty_accuracy": {
      "easy": 94.3,
      "medium": 71.2,
      "hard": 48.6
    }
  }
}
```

---

## 13. Assignment Management <a name="assignments"></a>

### 13.1 Create Assignment

```
POST /topics/{topic_id}/assignments
```
> Requires: `quiz:create`

**Request:**
```json
{
  "title": "Build a Simple Microservice",
  "description": "## Assignment Brief\nCreate a REST API microservice in Go...",
  "instructions": "Step by step instructions...",
  "due_date": "2025-05-01T23:59:59Z",
  "max_score": 100,
  "passing_score": 70,
  "submission_types": ["file_upload", "url", "text"],
  "allowed_file_types": ["pdf", "zip", "docx"],
  "max_file_size_mb": 50,
  "max_files": 3,
  "allow_late_submission": true,
  "late_penalty_percent_per_day": 10,
  "rubric": [
    { "criteria": "Code Quality", "max_points": 30, "description": "Clean, readable Go code" },
    { "criteria": "Functionality", "max_points": 40, "description": "All endpoints working correctly" },
    { "criteria": "Documentation", "max_points": 30, "description": "README and API docs" }
  ],
  "peer_review": false,
  "required_to_advance": true
}
```

---

### 13.2 Submit Assignment (Student)

```
POST /assignments/{assignment_id}/submit
Content-Type: multipart/form-data
```

**Request:**
```
text_response: "Optional text submission"
url: "https://github.com/naufal/my-microservice"
files[]: <file attachments>
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "submission_id": "sub_abc",
    "assignment_id": "asn_001",
    "status": "submitted | late",
    "submitted_at": "2025-04-17T20:00:00Z",
    "late_by_hours": null,
    "penalty_percent": 0,
    "files": [
      {
        "media_id": "med_abc",
        "name": "microservice.zip",
        "size_bytes": 2048000,
        "url": "https://cdn.lms.com/submissions/sub_abc/microservice.zip"
      }
    ]
  }
}
```

---

### 13.3 List Assignment Submissions (Instructor)

```
GET /assignments/{assignment_id}/submissions
```

**Query Params:**
```
page=1
per_page=20
status=submitted|graded|late|missing
sort_by=submitted_at|score|name
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "submission_id": "sub_abc",
        "student": { "id": "usr_abc", "name": "Naufal Rizky", "email": "..." },
        "status": "submitted",
        "submitted_at": "2025-04-17T20:00:00Z",
        "is_late": false,
        "grade": null
      }
    ],
    "summary": {
      "total": 145,
      "graded": 89,
      "ungraded": 56,
      "missing": 23,
      "avg_score": 78.4
    },
    "pagination": { ... }
  }
}
```

---

### 13.4 Grade Submission (Instructor)

```
PUT /assignments/{assignment_id}/submissions/{submission_id}/grade
```

**Request:**
```json
{
  "score": 85,
  "rubric_scores": [
    { "criteria": "Code Quality", "points": 25, "comment": "Good structure, minor improvements needed" },
    { "criteria": "Functionality", "points": 35, "comment": "All core features implemented" },
    { "criteria": "Documentation", "points": 25, "comment": "Excellent README" }
  ],
  "overall_feedback": "Great work overall! Consider adding unit tests in the next iteration.",
  "is_return_to_student": true
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "submission_id": "sub_abc",
    "score": 85,
    "max_score": 100,
    "percentage": 85,
    "passed": true,
    "feedback": "Great work overall!...",
    "rubric_scores": [ ... ],
    "graded_by": "usr_instructor",
    "graded_at": "2025-04-17T11:00:00Z"
  }
}
```

---

### 13.5 My Submissions (Student)

```
GET /assignments/my-submissions
```

---

## 14. Progress Tracking <a name="progress"></a>

### 14.1 Get Course Progress

```
GET /courses/{course_id}/my-progress
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "course_id": "crs_01HZK",
    "course_title": "Mastering Go Microservices",
    "overall_progress_percent": 45,
    "started_at": "2025-02-01T00:00:00Z",
    "estimated_completion_date": "2025-06-01T00:00:00Z",
    "last_accessed_at": "2025-04-16T20:00:00Z",
    "total_watch_time_minutes": 210,
    "is_completed": false,
    "completed_at": null,
    "subjects": [
      {
        "id": "subj_001",
        "title": "Introduction to Microservices",
        "progress_percent": 100,
        "is_completed": true,
        "completed_at": "2025-02-15T00:00:00Z",
        "topics": [
          {
            "id": "topic_001",
            "title": "What are Microservices?",
            "is_completed": true,
            "completed_at": "2025-02-10T00:00:00Z",
            "video_progress_percent": 100,
            "quiz_passed": true,
            "quiz_best_score": 90,
            "assignment_submitted": false
          }
        ]
      },
      {
        "id": "subj_002",
        "title": "Service Communication",
        "progress_percent": 60,
        "is_completed": false,
        "topics": [ ... ]
      }
    ],
    "quiz_summary": {
      "total_quizzes": 12,
      "attempted": 8,
      "passed": 6,
      "failed": 2,
      "avg_score": 82.5
    },
    "assignment_summary": {
      "total": 4,
      "submitted": 2,
      "graded": 1,
      "avg_score": 85
    }
  }
}
```

---

### 14.2 Mark Topic Complete

```
POST /topics/{topic_id}/complete
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "topic_id": "topic_001",
    "is_completed": true,
    "completed_at": "2025-04-17T10:30:00Z",
    "course_progress_percent": 46.9,
    "xp_earned": 50,
    "badges_earned": [],
    "next_topic": { "id": "topic_002", "title": "Monolith vs Microservices" }
  }
}
```

---

### 14.3 Overall Learning Progress (Student Dashboard)

```
GET /progress/overview
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "total_courses_enrolled": 12,
    "total_courses_completed": 7,
    "total_topics_completed": 215,
    "total_watch_time_minutes": 3420,
    "total_quizzes_taken": 45,
    "total_quizzes_passed": 38,
    "avg_quiz_score": 84.2,
    "total_assignments_submitted": 8,
    "total_certificates": 5,
    "current_streak_days": 14,
    "longest_streak_days": 21,
    "learning_this_week_minutes": 120,
    "learning_goal_weekly_minutes": 180,
    "weekly_progress_percent": 66.7,
    "recent_activity": [
      {
        "type": "topic_completed",
        "topic_title": "gRPC Setup",
        "course_title": "Mastering Go Microservices",
        "timestamp": "2025-04-16T20:00:00Z"
      }
    ],
    "level": {
      "current": 5,
      "xp": 4200,
      "xp_next": 5000,
      "progress_percent": 84
    }
  }
}
```

---

### 14.4 Progress Report Export (Admin/Instructor)

```
POST /courses/{course_id}/progress/export
```

**Request:**
```json
{
  "format": "csv | xlsx | pdf",
  "include_fields": ["name", "email", "progress", "last_active", "quiz_scores", "assignments"],
  "filters": {
    "min_progress": 0,
    "max_progress": 100,
    "enrolled_from": "2025-01-01",
    "enrolled_to": "2025-04-17"
  }
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "job_id": "export_abc",
    "status": "queued",
    "estimated_time_seconds": 30,
    "download_url": null
  }
}
```

```
GET /exports/{job_id}
```

**Response 200 (ready):**
```json
{
  "success": true,
  "data": {
    "job_id": "export_abc",
    "status": "ready",
    "download_url": "https://cdn.lms.com/exports/export_abc.xlsx",
    "expires_at": "2025-04-17T11:00:00Z"
  }
}
```

---

## 15. Scoring & Grading <a name="scoring"></a>

### 15.1 Grade Configuration (Instructor)

```
POST /courses/{course_id}/grading
PUT  /courses/{course_id}/grading
GET  /courses/{course_id}/grading
```

**Request:**
```json
{
  "grading_scheme": "percentage | points | pass_fail | letter",
  "grade_weights": {
    "quizzes": 40,
    "assignments": 40,
    "participation": 10,
    "final_exam": 10
  },
  "letter_grades": [
    { "grade": "A", "min_percent": 90, "max_percent": 100, "gpa": 4.0 },
    { "grade": "B", "min_percent": 80, "max_percent": 89.99, "gpa": 3.0 },
    { "grade": "C", "min_percent": 70, "max_percent": 79.99, "gpa": 2.0 },
    { "grade": "D", "min_percent": 60, "max_percent": 69.99, "gpa": 1.0 },
    { "grade": "F", "min_percent": 0, "max_percent": 59.99, "gpa": 0.0 }
  ],
  "passing_grade": "C",
  "drop_lowest_quiz_count": 1
}
```

---

### 15.2 Get Student Grade (Student - own | Instructor/Admin - any)

```
GET /courses/{course_id}/grades/me
GET /courses/{course_id}/students/{user_id}/grades
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "user_id": "usr_abc",
    "course_id": "crs_01HZK",
    "overall_score": 82.5,
    "letter_grade": "B",
    "gpa_equivalent": 3.0,
    "passed": true,
    "breakdown": {
      "quizzes": {
        "weight": 40,
        "avg_score": 84.2,
        "weighted_score": 33.68,
        "items": [
          { "quiz_id": "quiz_001", "title": "Fundamentals Quiz", "best_score": 85, "attempts": 2 }
        ]
      },
      "assignments": {
        "weight": 40,
        "avg_score": 82.5,
        "weighted_score": 33,
        "items": [
          { "assignment_id": "asn_001", "title": "Build a Microservice", "score": 85, "max_score": 100 }
        ]
      },
      "participation": {
        "weight": 10,
        "score": 80,
        "weighted_score": 8
      },
      "final_exam": {
        "weight": 10,
        "score": 78,
        "weighted_score": 7.8
      }
    },
    "ranking": {
      "rank": 45,
      "percentile": 87.3,
      "total_students": 342
    }
  }
}
```

---

### 15.3 Class Grades Overview (Instructor)

```
GET /courses/{course_id}/grades
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "summary": {
      "avg_score": 74.3,
      "median_score": 76.0,
      "highest_score": 98.5,
      "lowest_score": 12.0,
      "std_deviation": 14.2,
      "pass_rate": 82.4,
      "grade_distribution": {
        "A": { "count": 89, "percent": 26.0 },
        "B": { "count": 156, "percent": 45.6 },
        "C": { "count": 77, "percent": 22.5 },
        "D": { "count": 15, "percent": 4.4 },
        "F": { "count": 5, "percent": 1.5 }
      }
    },
    "items": [ ...array of student grade objects ],
    "pagination": { ... }
  }
}
```

---

### 15.4 XP & Leveling System

**XP Sources:**
- Topic Completed: 50 XP
- Quiz Passed (first try): 100 XP
- Quiz Passed (retry): 50 XP
- Assignment Submitted: 75 XP
- Assignment Graded (pass): 150 XP
- Course Completed: 500 XP
- Daily Login Streak: 10-50 XP (escalating)
- Comment Posted: 5 XP
- Review Posted: 20 XP
- Badge Earned: variable

**Level Thresholds:**

| Level | Name | XP Required |
|---|---|---|
| 1 | Beginner | 0 |
| 2 | Explorer | 500 |
| 3 | Learner | 1,500 |
| 4 | Practitioner | 3,500 |
| 5 | Advanced Learner | 7,000 |
| 6 | Expert | 12,000 |
| 7 | Master | 20,000 |
| 8 | Champion | 30,000 |
| 9 | Legend | 50,000 |
| 10 | Grand Master | 100,000 |

```
GET /users/me/xp-history
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "total_xp": 4200,
    "current_level": 5,
    "next_level_xp": 5000,
    "history": [
      {
        "xp": 100,
        "source": "quiz_passed",
        "description": "Passed 'Microservices Fundamentals Quiz' on first try",
        "earned_at": "2025-04-17T10:09:03Z"
      }
    ]
  }
}
```

---

## 16. Leaderboard <a name="leaderboard"></a>

### 16.1 Global Leaderboard

```
GET /leaderboard
```

**Query Params:**
```
type=xp|quiz_score|completion|streak
period=all_time|monthly|weekly
course_id=crs_abc (optional — course-specific)
limit=50
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "type": "xp",
    "period": "monthly",
    "updated_at": "2025-04-17T09:00:00Z",
    "my_rank": {
      "rank": 127,
      "xp": 4200,
      "percentile": 93.2
    },
    "items": [
      {
        "rank": 1,
        "user": {
          "id": "usr_xyz",
          "name": "Budi Santoso",
          "avatar_url": "...",
          "level": 9,
          "badge_url": "..."
        },
        "score": 12400,
        "is_me": false
      },
      {
        "rank": 127,
        "user": {
          "id": "usr_abc",
          "name": "Naufal Rizky",
          "avatar_url": "...",
          "level": 5
        },
        "score": 4200,
        "is_me": true
      }
    ]
  }
}
```

---

### 16.2 Course Leaderboard

```
GET /courses/{course_id}/leaderboard
```

---

## 17. Certificate Management <a name="certificates"></a>

> Available for PRO and ENTERPRISE packages only

### 17.1 Issue Certificate

Automatically issued when course completion criteria are met. Can also be manually issued by instructor.

```
POST /courses/{course_id}/students/{user_id}/certificate/issue
```
> Requires: `certificate:issue`

**Request:**
```json
{
  "override_completion_check": false,
  "custom_note": "Exceptional performance"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "certificate_id": "cert_abc",
    "certificate_number": "LMS-2025-00842",
    "user_name": "Naufal Rizky",
    "course_title": "Mastering Go Microservices",
    "instructor_name": "Andi Wijaya",
    "issued_at": "2025-04-17T10:00:00Z",
    "pdf_url": "https://cdn.lms.com/certificates/cert_abc.pdf",
    "image_url": "https://cdn.lms.com/certificates/cert_abc.jpg",
    "verify_url": "https://lms.com/verify/LMS-2025-00842",
    "linkedin_share_url": "https://www.linkedin.com/profile/add?...",
    "score": 85.2,
    "grade": "B"
  }
}
```

---

### 17.2 My Certificates

```
GET /certificates/me
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "certificate_id": "cert_abc",
      "certificate_number": "LMS-2025-00842",
      "course": {
        "id": "crs_01HZK",
        "title": "Mastering Go Microservices",
        "thumbnail_url": "..."
      },
      "issued_at": "2025-04-17T10:00:00Z",
      "score": 85.2,
      "grade": "B",
      "pdf_url": "...",
      "verify_url": "..."
    }
  ]
}
```

---

### 17.3 Verify Certificate (Public)

```
GET /certificates/verify/{certificate_number}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "is_valid": true,
    "certificate_number": "LMS-2025-00842",
    "holder_name": "Naufal Rizky",
    "course_title": "Mastering Go Microservices",
    "issuer": "LMS Platform",
    "issued_at": "2025-04-17T10:00:00Z",
    "expired_at": null
  }
}
```

---

### 17.4 Certificate Template Management (Admin)

```
GET    /admin/certificate-templates
POST   /admin/certificate-templates
PUT    /admin/certificate-templates/{template_id}
DELETE /admin/certificate-templates/{template_id}
```

**Create Template Request:**
```json
{
  "name": "Default Certificate",
  "html_template": "<html>...Handlebars template...</html>",
  "variables": ["user_name", "course_title", "date", "score", "grade", "certificate_number"],
  "is_default": true,
  "orientation": "landscape | portrait",
  "paper_size": "A4 | Letter"
}
```

---

## 18. Comment & Discussion <a name="comments"></a>

### 18.1 Post Comment

```
POST /topics/{topic_id}/comments
```

**Request:**
```json
{
  "content": "Great explanation! Quick question — how does this relate to service mesh?",
  "parent_id": null,
  "attachment_url": null,
  "timestamp_seconds": 342
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "cmt_abc",
    "topic_id": "topic_001",
    "content": "Great explanation!...",
    "user": {
      "id": "usr_abc",
      "name": "Naufal Rizky",
      "avatar_url": "...",
      "role": "student"
    },
    "parent_id": null,
    "reply_count": 0,
    "like_count": 0,
    "is_pinned": false,
    "is_instructor_response": false,
    "timestamp_seconds": 342,
    "created_at": "2025-04-17T10:30:00Z"
  }
}
```

---

### 18.2 Reply to Comment

```
POST /comments/{comment_id}/replies
```

**Request:**
```json
{
  "content": "Great question! Service mesh handles cross-cutting concerns like...",
  "mention_user_ids": ["usr_abc"]
}
```

---

### 18.3 List Comments

```
GET /topics/{topic_id}/comments
```

**Query Params:**
```
page=1
per_page=20
sort_by=newest|oldest|most_liked|pinned_first
parent_only=true (top-level only)
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "cmt_abc",
        "content": "...",
        "user": { ... },
        "parent_id": null,
        "replies": [
          {
            "id": "cmt_def",
            "content": "Great question!...",
            "user": { "id": "usr_instructor", "name": "Andi Wijaya", "role": "instructor" },
            "like_count": 12,
            "is_instructor_response": true,
            "created_at": "..."
          }
        ],
        "reply_count": 3,
        "like_count": 8,
        "is_liked_by_me": false,
        "is_pinned": false,
        "is_reported": false,
        "timestamp_seconds": 342,
        "created_at": "2025-04-17T10:30:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 18.4 Update Comment

```
PUT /comments/{comment_id}
```

**Request:**
```json
{
  "content": "Updated comment text"
}
```

---

### 18.5 Delete Comment

```
DELETE /comments/{comment_id}
```

---

### 18.6 Pin Comment (Instructor / Moderator)

```
POST /comments/{comment_id}/pin
DELETE /comments/{comment_id}/pin
```

---

### 18.7 Report Comment

```
POST /comments/{comment_id}/report
```

**Request:**
```json
{
  "reason": "spam | hate_speech | off_topic | inappropriate | misinformation",
  "description": "Optional additional context"
}
```

---

## 19. Like & Reaction <a name="likes"></a>

### 19.1 Like / Unlike — Unified Endpoint

```
POST   /{resource_type}/{resource_id}/like
DELETE /{resource_type}/{resource_id}/like
```

Resource types: `topics | comments | courses | reviews`

**Response 200 (POST):**
```json
{
  "success": true,
  "data": {
    "resource_type": "comment",
    "resource_id": "cmt_abc",
    "total_likes": 9,
    "is_liked": true
  }
}
```

---

### 19.2 Bookmark / Unbookmark

```
POST   /bookmarks
DELETE /bookmarks/{bookmark_id}
GET    /bookmarks
```

**Create Bookmark Request:**
```json
{
  "resource_type": "course | topic | material",
  "resource_id": "crs_01HZK",
  "note": "Review this later — important pattern"
}
```

**List Bookmarks Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "bookmark_id": "bkm_abc",
        "resource_type": "topic",
        "resource": {
          "id": "topic_001",
          "title": "gRPC Setup",
          "course_title": "Mastering Go Microservices",
          "thumbnail_url": "..."
        },
        "note": "Review this later",
        "created_at": "..."
      }
    ]
  }
}
```

---

## 20. Notification System <a name="notifications"></a>

### 20.1 Get My Notifications

```
GET /notifications
```

**Query Params:**
```
page=1
per_page=20
is_read=true|false
type=system|course|quiz|grade|comment|achievement|payment
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "unread_count": 5,
    "items": [
      {
        "id": "notif_abc",
        "type": "grade",
        "title": "Assignment Graded",
        "body": "Your assignment 'Build a Microservice' has been graded: 85/100",
        "data": {
          "course_id": "crs_01HZK",
          "assignment_id": "asn_001",
          "score": 85
        },
        "action_url": "/courses/crs_01HZK/assignments/asn_001",
        "is_read": false,
        "created_at": "2025-04-17T11:00:00Z"
      },
      {
        "id": "notif_def",
        "type": "achievement",
        "title": "Badge Earned! 🏆",
        "body": "You earned the 'Quiz Master' badge!",
        "data": { "badge_id": "bdg_quiz_master" },
        "is_read": true,
        "created_at": "2025-04-15T09:00:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 20.2 Mark Notifications Read

```
POST /notifications/read
```

**Request:**
```json
{
  "notification_ids": ["notif_abc", "notif_def"],
  "mark_all": false
}
```

---

### 20.3 Delete Notifications

```
DELETE /notifications/{notification_id}
DELETE /notifications/all
```

---

### 20.4 Notification Preferences

```
GET /notifications/preferences
PUT /notifications/preferences
```

**Request:**
```json
{
  "channels": {
    "email": {
      "enabled": true,
      "types": ["grade", "achievement", "payment", "system"]
    },
    "push": {
      "enabled": true,
      "types": ["comment_reply", "grade", "achievement"]
    },
    "in_app": {
      "enabled": true,
      "types": ["all"]
    }
  },
  "quiet_hours": {
    "enabled": true,
    "start_time": "22:00",
    "end_time": "07:00",
    "timezone": "Asia/Jakarta"
  }
}
```

---

### 20.5 Broadcast Notification (Admin / Instructor)

```
POST /admin/notifications/broadcast
```
> Requires: `notification:broadcast`

**Request:**
```json
{
  "title": "New Course Released!",
  "body": "Check out our newest course: Advanced Kubernetes",
  "type": "announcement",
  "target": {
    "type": "all | role | package | course | user_list",
    "role": null,
    "package_ids": ["pro", "enterprise"],
    "course_id": null,
    "user_ids": []
  },
  "action_url": "/courses/crs_new",
  "channels": ["email", "push", "in_app"],
  "schedule_at": null
}
```

---

### 20.6 Register Push Token

```
POST /notifications/push-token
DELETE /notifications/push-token
```

**Request:**
```json
{
  "token": "fcm_or_apns_token_here",
  "platform": "ios | android | web",
  "device_id": "device_uuid"
}
```

---

## 21. Analytics & Reporting <a name="analytics"></a>

### 21.1 Platform Overview (Admin)

```
GET /admin/analytics/overview
```

**Query Params:**
```
from=2025-01-01
to=2025-04-17
granularity=day|week|month
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "period": { "from": "2025-01-01", "to": "2025-04-17" },
    "users": {
      "total": 45230,
      "new_this_period": 3420,
      "active_this_period": 18900,
      "churn_count": 234,
      "growth_percent": 8.2
    },
    "subscriptions": {
      "total_active": 12450,
      "new_this_period": 890,
      "mrr": 372150000,
      "arr": 4465800000,
      "mrr_growth_percent": 12.4,
      "by_package": {
        "free": 28000,
        "basic": 8000,
        "pro": 3800,
        "enterprise": 650
      }
    },
    "revenue": {
      "total_this_period": 1234567890,
      "currency": "IDR",
      "by_package": {
        "basic": 120000000,
        "pro": 890000000,
        "enterprise": 224567890
      }
    },
    "content": {
      "total_courses": 148,
      "total_enrollments_this_period": 5670,
      "total_completions_this_period": 1240,
      "total_video_hours_watched": 89430,
      "total_quiz_attempts": 24560
    },
    "engagement": {
      "avg_daily_active_users": 4230,
      "avg_session_duration_minutes": 28.4,
      "avg_courses_per_student": 3.2,
      "completion_rate": 34.2
    }
  }
}
```

---

### 21.2 Revenue Analytics (Admin)

```
GET /admin/analytics/revenue
```

**Query Params:**
```
from=2025-01-01
to=2025-04-17
granularity=day|week|month
group_by=package|country|coupon
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "chart": [
      { "date": "2025-01", "revenue": 890000000, "subscriptions": 234 },
      { "date": "2025-02", "revenue": 1020000000, "subscriptions": 289 },
      { "date": "2025-03", "revenue": 1150000000, "subscriptions": 312 }
    ],
    "total": 3060000000,
    "currency": "IDR",
    "top_revenue_countries": [
      { "country": "ID", "revenue": 2800000000, "percent": 91.5 },
      { "country": "MY", "revenue": 200000000, "percent": 6.5 }
    ],
    "churn_rate": 2.4,
    "ltv_avg": 8900000
  }
}
```

---

### 21.3 Course Analytics (Instructor)

```
GET /courses/{course_id}/analytics
```

**Query Params:**
```
from=2025-01-01
to=2025-04-17
granularity=day|week|month
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "overview": {
      "total_students": 3420,
      "new_enrollments_period": 234,
      "completion_rate": 34.2,
      "avg_progress": 52.4,
      "avg_rating": 4.8,
      "total_watch_hours": 27360,
      "total_revenue": 1024000000
    },
    "enrollment_trend": [
      { "date": "2025-01", "new_enrollments": 450, "completions": 120 }
    ],
    "drop_off_analysis": [
      {
        "topic_id": "topic_015",
        "topic_title": "Kubernetes Deployment",
        "subject_title": "DevOps",
        "drop_off_count": 234,
        "drop_off_percent": 12.4,
        "avg_watch_percent_at_dropout": 34.2
      }
    ],
    "content_engagement": [
      {
        "topic_id": "topic_001",
        "title": "Intro to Microservices",
        "type": "video",
        "views": 3200,
        "avg_completion_percent": 89.4,
        "comments": 45,
        "likes": 234
      }
    ],
    "quiz_performance": [
      {
        "quiz_id": "quiz_001",
        "title": "Fundamentals Quiz",
        "attempts": 2890,
        "pass_rate": 72.4,
        "avg_score": 74.2,
        "avg_attempts_to_pass": 1.4
      }
    ],
    "student_activity_heatmap": [
      { "day_of_week": 1, "hour": 9, "activity_count": 234 },
      { "day_of_week": 3, "hour": 20, "activity_count": 456 }
    ]
  }
}
```

---

### 21.4 Student Analytics (Personal)

```
GET /analytics/me
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "learning_streak": {
      "current": 14,
      "longest": 21,
      "this_month_active_days": 18
    },
    "weekly_hours": [
      { "week": "2025-W14", "hours": 4.5 },
      { "week": "2025-W15", "hours": 6.2 }
    ],
    "learning_by_day": {
      "Monday": 45,
      "Tuesday": 30,
      "Wednesday": 90,
      "Thursday": 60,
      "Friday": 120,
      "Saturday": 45,
      "Sunday": 20
    },
    "skill_map": [
      { "skill": "Go", "progress_percent": 78 },
      { "skill": "Microservices", "progress_percent": 65 },
      { "skill": "gRPC", "progress_percent": 45 }
    ],
    "strengths": ["Go Basics", "REST APIs", "PostgreSQL"],
    "areas_to_improve": ["Kubernetes", "CI/CD"],
    "recommended_topics": [
      {
        "topic_id": "topic_abc",
        "title": "CI/CD with GitHub Actions",
        "course_title": "DevOps Fundamentals",
        "reason": "Complements your current learning path"
      }
    ]
  }
}
```

---

### 21.5 Instructor Analytics

```
GET /analytics/instructor
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "total_courses": 5,
    "total_students": 12450,
    "total_revenue": 8900000000,
    "avg_rating": 4.85,
    "total_reviews": 3421,
    "completion_rate": 38.4,
    "monthly_revenue": [
      { "month": "2025-01", "revenue": 890000000 },
      { "month": "2025-02", "revenue": 1020000000 }
    ],
    "top_courses": [
      {
        "id": "crs_01HZK",
        "title": "Mastering Go Microservices",
        "students": 3420,
        "revenue": 4500000000,
        "rating": 4.8
      }
    ],
    "student_messages_unread": 23,
    "assignments_pending_grade": 56
  }
}
```

---

## 22. Dashboard <a name="dashboard"></a>

### 22.1 Student Dashboard

```
GET /dashboard/student
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "welcome_message": "Good morning, Naufal! 🌞 Keep it up!",
    "streak": {
      "current_days": 14,
      "message": "You're on a 14-day streak!"
    },
    "learning_goal": {
      "weekly_target_minutes": 180,
      "completed_minutes": 120,
      "percent": 66.7,
      "days_remaining_in_week": 3
    },
    "continue_learning": [
      {
        "course_id": "crs_01HZK",
        "course_title": "Mastering Go Microservices",
        "thumbnail_url": "...",
        "last_topic": {
          "id": "topic_015",
          "title": "Kubernetes Deployment",
          "duration_minutes": 20,
          "resume_seconds": 340
        },
        "progress_percent": 45
      }
    ],
    "upcoming_deadlines": [
      {
        "type": "assignment",
        "title": "Build a Microservice",
        "course_title": "Mastering Go Microservices",
        "due_date": "2025-05-01T23:59:59Z",
        "days_remaining": 14
      }
    ],
    "recent_achievements": [
      {
        "badge_id": "bdg_quiz_master",
        "name": "Quiz Master",
        "description": "Pass 10 quizzes with >90% score",
        "icon_url": "...",
        "earned_at": "2025-04-15T09:00:00Z"
      }
    ],
    "recommended_courses": [ ... ],
    "announcements": [
      {
        "id": "ann_abc",
        "title": "New Course: Advanced Kubernetes",
        "body": "...",
        "created_at": "..."
      }
    ],
    "level": {
      "current": 5,
      "name": "Advanced Learner",
      "xp": 4200,
      "xp_next": 5000,
      "progress_percent": 84,
      "badge_url": "..."
    }
  }
}
```

---

### 22.2 Admin Dashboard

```
GET /dashboard/admin
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "quick_stats": {
      "total_users": 45230,
      "new_users_today": 42,
      "active_users_today": 4230,
      "total_courses": 148,
      "revenue_today": 12500000,
      "revenue_this_month": 1150000000,
      "pending_reviews": 23,
      "pending_grades": 89
    },
    "recent_signups": [ ...5 most recent users ],
    "top_courses_this_week": [ ...5 courses by enrollment ],
    "revenue_chart": [
      { "date": "2025-04-11", "revenue": 38000000 },
      { "date": "2025-04-12", "revenue": 42000000 }
    ],
    "package_distribution": {
      "free": 28000,
      "basic": 8000,
      "pro": 3800,
      "enterprise": 650
    },
    "alerts": [
      {
        "type": "warning",
        "message": "5 videos stuck in processing queue > 1 hour",
        "action_url": "/admin/videos?status=processing"
      },
      {
        "type": "info",
        "message": "Storage at 39% capacity"
      }
    ],
    "content_moderation_queue": {
      "pending_reports": 12,
      "pending_course_reviews": 5
    }
  }
}
```

---

### 22.3 Instructor Dashboard

```
GET /dashboard/instructor
```

---

## 23. Search & Discovery <a name="search"></a>

### 23.1 Global Search

```
GET /search
```

**Query Params:**
```
q=golang microservices
type=all|courses|topics|instructors|materials
page=1
per_page=20
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "query": "golang microservices",
    "total_results": 234,
    "courses": {
      "total": 12,
      "items": [ ... ]
    },
    "topics": {
      "total": 45,
      "items": [ ... ]
    },
    "instructors": {
      "total": 3,
      "items": [ ... ]
    },
    "suggestions": ["go microservices", "golang gRPC", "golang API"]
  }
}
```

---

### 23.2 Course Search (Advanced)

```
GET /search/courses
```

**Query Params:** (full set)
```
q=golang
category_id=cat_backend
subcategory_id=subcat_go
level=beginner|intermediate|advanced
language=id|en
min_duration_minutes=60
max_duration_minutes=600
min_rating=4.0
is_free=false
package=basic|pro|enterprise
instructor_id=usr_abc
tag=go,microservices
has_certificate=true
sort_by=relevance|newest|popular|rating|price
page=1
per_page=20
```

---

### 23.3 Autocomplete

```
GET /search/autocomplete?q=gol
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    "golang",
    "golang microservices",
    "golang gRPC tutorial",
    "golang REST API"
  ]
}
```

---

### 23.4 AI-Powered Course Recommendations

```
GET /recommendations/courses
```
> PRO and ENTERPRISE only

**Response 200:**
```json
{
  "success": true,
  "data": {
    "personalized": [
      {
        "course_id": "crs_xyz",
        "title": "Advanced Kubernetes",
        "reason": "Based on your Go microservices progress",
        "match_score": 94.2
      }
    ],
    "trending_in_category": [ ... ],
    "because_you_enrolled": [ ... ],
    "new_from_instructors": [ ... ]
  }
}
```

---

## 24. Content Moderation <a name="moderation"></a>

### 24.1 List Reports (Moderator/Admin)

```
GET /admin/moderation/reports
```

**Query Params:**
```
status=pending|reviewed|resolved|dismissed
type=comment|course|review
page=1
per_page=20
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "report_id": "rpt_abc",
        "type": "comment",
        "status": "pending",
        "reason": "spam",
        "description": "...",
        "reported_by": { "id": "usr_abc", "name": "..." },
        "content": {
          "id": "cmt_xyz",
          "body": "Buy cheap meds at...",
          "author": { "id": "usr_spammer", "name": "..." }
        },
        "created_at": "2025-04-17T09:00:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 24.2 Review Report

```
PUT /admin/moderation/reports/{report_id}
```

**Request:**
```json
{
  "action": "dismiss | warn_user | delete_content | ban_user",
  "resolution_note": "Confirmed spam. Content removed and user warned.",
  "warn_message": "Your comment was removed for violating community guidelines."
}
```

---

### 24.3 Content Review Queue (Admin)

```
GET /admin/moderation/content-queue
```

Courses awaiting review before publishing:

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "course_id": "crs_abc",
        "title": "...",
        "instructor": { ... },
        "submitted_for_review_at": "...",
        "checklist": {
          "title_ok": true,
          "description_complete": true,
          "thumbnail_uploaded": true,
          "minimum_topics_met": true,
          "preview_video_ok": false
        }
      }
    ]
  }
}
```

---

### 24.4 Approve / Reject Course

```
POST /admin/moderation/courses/{course_id}/approve
POST /admin/moderation/courses/{course_id}/reject
```

**Reject Request:**
```json
{
  "reasons": ["preview_video_missing", "description_too_short"],
  "message": "Please add a preview video and expand your course description to at least 200 words.",
  "notify_instructor": true
}
```

---

## 25. Admin Panel APIs <a name="admin"></a>

### 25.1 System Settings

```
GET /admin/settings
PUT /admin/settings
```

**Settings Object:**
```json
{
  "platform": {
    "name": "EduPlatform",
    "tagline": "Learn. Build. Grow.",
    "logo_url": "...",
    "favicon_url": "...",
    "primary_color": "#10B981",
    "support_email": "support@lms.com",
    "default_language": "id",
    "timezone": "Asia/Jakarta"
  },
  "registration": {
    "enabled": true,
    "require_email_verification": true,
    "allow_oauth": true,
    "default_role": "student",
    "default_package": "free"
  },
  "content": {
    "require_course_review": true,
    "auto_approve_instructors": false,
    "allow_instructor_registration": true,
    "max_video_size_gb": 5,
    "max_document_size_mb": 50
  },
  "gamification": {
    "xp_enabled": true,
    "leaderboard_enabled": true,
    "badges_enabled": true,
    "streak_enabled": true,
    "certificates_enabled": true
  },
  "payments": {
    "currency": "IDR",
    "payment_providers": ["xendit", "midtrans"],
    "trial_days": 7,
    "vat_percent": 11
  },
  "email": {
    "from_name": "EduPlatform",
    "from_email": "noreply@lms.com",
    "provider": "sendgrid | ses | smtp"
  }
}
```

---

### 25.2 Audit Log (Admin)

```
GET /admin/audit-log
```

**Query Params:**
```
page=1
per_page=50
actor_id=usr_abc
action=user.ban|course.publish|package.create
from=2025-04-01
to=2025-04-17
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "aud_abc",
        "actor": { "id": "usr_admin", "name": "Admin User", "role": "admin" },
        "action": "user.ban",
        "resource_type": "user",
        "resource_id": "usr_spammer",
        "metadata": {
          "reason": "Spam activity",
          "duration_days": 30
        },
        "ip": "203.0.113.1",
        "timestamp": "2025-04-17T09:00:00Z"
      }
    ],
    "pagination": { ... }
  }
}
```

---

### 25.3 Badge Management (Admin)

```
GET    /admin/badges
POST   /admin/badges
PUT    /admin/badges/{badge_id}
DELETE /admin/badges/{badge_id}
```

**Create Badge Request:**
```json
{
  "name": "Quiz Master",
  "description": "Pass 10 quizzes with a score ≥ 90%",
  "icon_url": "https://cdn.lms.com/badges/quiz_master.png",
  "xp_reward": 500,
  "criteria": {
    "type": "quiz_pass_count",
    "threshold": 10,
    "min_score_percent": 90
  },
  "is_active": true,
  "rarity": "rare"
}
```

---

### 25.4 Email Template Management (Admin)

```
GET    /admin/email-templates
PUT    /admin/email-templates/{template_id}
POST   /admin/email-templates/{template_id}/preview
```

**Templates:** `welcome | email_verification | password_reset | enrollment_confirmation | quiz_results | assignment_graded | certificate_issued | subscription_created | subscription_expiring | subscription_cancelled | new_comment_reply | course_published | announcement`

---

### 25.5 Feature Flag Management (Admin)

```
GET /admin/feature-flags
PUT /admin/feature-flags/{flag_id}
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "ai_recommendations",
      "name": "AI Recommendations",
      "description": "Show personalized AI course recommendations",
      "enabled": true,
      "rollout_percent": 100,
      "allowed_packages": ["pro", "enterprise"]
    }
  ]
}
```

---

## 26. Webhook & Integration <a name="webhooks"></a>

### 26.1 Create Webhook

```
POST /admin/webhooks
```

**Request:**
```json
{
  "url": "https://your-system.com/lms-webhook",
  "secret": "your_signing_secret",
  "events": [
    "user.registered",
    "user.enrolled",
    "course.completed",
    "quiz.passed",
    "payment.succeeded",
    "payment.failed",
    "subscription.created",
    "subscription.cancelled",
    "certificate.issued"
  ],
  "is_active": true
}
```

### Webhook Payload Format

```json
{
  "event": "course.completed",
  "timestamp": "2025-04-17T10:30:00Z",
  "webhook_id": "wh_abc",
  "data": {
    "user_id": "usr_abc",
    "course_id": "crs_01HZK",
    "certificate_id": "cert_abc",
    "score": 85.2,
    "completed_at": "2025-04-17T10:30:00Z"
  },
  "signature": "sha256=abc123..."
}
```

---

### 26.2 List / Update / Delete Webhooks

```
GET    /admin/webhooks
PUT    /admin/webhooks/{webhook_id}
DELETE /admin/webhooks/{webhook_id}
POST   /admin/webhooks/{webhook_id}/test
```

---

### 26.3 Webhook Delivery Logs

```
GET /admin/webhooks/{webhook_id}/deliveries
```

---

## 27. Error Reference <a name="errors"></a>

### Standard Error Format

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable message",
    "details": [],
    "trace_id": "req_abc123"
  }
}
```

### Error Codes

| HTTP Status | Code | Description |
|---|---|---|
| 400 | `VALIDATION_ERROR` | Request body validation failed |
| 400 | `INVALID_FILE_TYPE` | Unsupported file format |
| 400 | `FILE_TOO_LARGE` | File exceeds size limit |
| 400 | `QUIZ_ALREADY_SUBMITTED` | Attempt already finalized |
| 400 | `INVALID_COUPON` | Coupon invalid or expired |
| 401 | `UNAUTHORIZED` | Missing or invalid token |
| 401 | `TOKEN_EXPIRED` | JWT expired |
| 401 | `INVALID_CREDENTIALS` | Wrong email/password |
| 403 | `FORBIDDEN` | Insufficient permissions |
| 403 | `PACKAGE_REQUIRED` | Feature requires upgrade |
| 403 | `ATTEMPTS_EXHAUSTED` | No quiz attempts remaining |
| 403 | `NOT_ENROLLED` | Must enroll first |
| 403 | `EMAIL_NOT_VERIFIED` | Email verification required |
| 403 | `ACCOUNT_BANNED` | User account is banned |
| 403 | `ACCOUNT_INACTIVE` | User account is inactive |
| 404 | `NOT_FOUND` | Resource not found |
| 409 | `ALREADY_ENROLLED` | Already enrolled in course |
| 409 | `ALREADY_EXISTS` | Resource already exists |
| 409 | `REVIEW_EXISTS` | Already reviewed this course |
| 422 | `UNPROCESSABLE` | Business logic validation failed |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |
| 503 | `SERVICE_UNAVAILABLE` | Maintenance mode |

### Validation Error Detail

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Request validation failed",
    "details": [
      { "field": "email", "message": "must be a valid email address" },
      { "field": "password", "message": "must be at least 8 characters" }
    ]
  }
}
```

---

## 28. Data Models (Full Schema) <a name="models"></a>

### PostgreSQL Tables

```sql
-- Users
CREATE TABLE users (
  id          VARCHAR(30) PRIMARY KEY,
  name        VARCHAR(255) NOT NULL,
  email       VARCHAR(255) UNIQUE NOT NULL,
  phone       VARCHAR(20),
  password_hash VARCHAR(255),
  avatar_url  TEXT,
  bio         TEXT,
  role        VARCHAR(30) NOT NULL DEFAULT 'student',
  level       INT NOT NULL DEFAULT 1,
  xp          BIGINT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  is_banned   BOOLEAN NOT NULL DEFAULT FALSE,
  ban_reason  TEXT,
  banned_until TIMESTAMPTZ,
  email_verified BOOLEAN NOT NULL DEFAULT FALSE,
  email_verified_at TIMESTAMPTZ,
  last_login_at TIMESTAMPTZ,
  streak_days INT NOT NULL DEFAULT 0,
  last_streak_date DATE,
  preferences JSONB NOT NULL DEFAULT '{}',
  oauth_provider VARCHAR(30),
  oauth_provider_id VARCHAR(255),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Packages
CREATE TABLE packages (
  id          VARCHAR(30) PRIMARY KEY,
  name        VARCHAR(100) NOT NULL,
  description TEXT,
  price_monthly BIGINT NOT NULL DEFAULT 0,
  price_yearly  BIGINT NOT NULL DEFAULT 0,
  currency    VARCHAR(10) NOT NULL DEFAULT 'IDR',
  features    JSONB NOT NULL DEFAULT '[]',
  limits      JSONB NOT NULL DEFAULT '{}',
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  is_popular  BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order  INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Subscriptions
CREATE TABLE subscriptions (
  id              VARCHAR(30) PRIMARY KEY,
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  package_id      VARCHAR(30) NOT NULL REFERENCES packages(id),
  status          VARCHAR(30) NOT NULL DEFAULT 'pending_payment',
  billing_cycle   VARCHAR(20) NOT NULL,
  amount          BIGINT NOT NULL,
  currency        VARCHAR(10) NOT NULL DEFAULT 'IDR',
  auto_renew      BOOLEAN NOT NULL DEFAULT TRUE,
  started_at      TIMESTAMPTZ,
  expires_at      TIMESTAMPTZ,
  cancelled_at    TIMESTAMPTZ,
  cancel_reason   TEXT,
  payment_provider VARCHAR(50),
  external_ref    VARCHAR(255),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Courses
CREATE TABLE courses (
  id              VARCHAR(30) PRIMARY KEY,
  title           VARCHAR(500) NOT NULL,
  slug            VARCHAR(500) UNIQUE NOT NULL,
  description     TEXT,
  short_description TEXT,
  thumbnail_url   TEXT,
  preview_video_id VARCHAR(30),
  category_id     VARCHAR(30) NOT NULL,
  subcategory_id  VARCHAR(30),
  instructor_id   VARCHAR(30) NOT NULL REFERENCES users(id),
  level           VARCHAR(30) NOT NULL DEFAULT 'all',
  language        VARCHAR(10) NOT NULL DEFAULT 'id',
  tags            TEXT[] NOT NULL DEFAULT '{}',
  what_you_learn  JSONB NOT NULL DEFAULT '[]',
  requirements    JSONB NOT NULL DEFAULT '[]',
  target_audience JSONB NOT NULL DEFAULT '[]',
  required_packages TEXT[] NOT NULL DEFAULT '{}',
  is_free         BOOLEAN NOT NULL DEFAULT FALSE,
  is_published    BOOLEAN NOT NULL DEFAULT FALSE,
  is_featured     BOOLEAN NOT NULL DEFAULT FALSE,
  is_bestseller   BOOLEAN NOT NULL DEFAULT FALSE,
  certificate_available BOOLEAN NOT NULL DEFAULT FALSE,
  status          VARCHAR(30) NOT NULL DEFAULT 'draft',
  published_at    TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Subjects
CREATE TABLE subjects (
  id              VARCHAR(30) PRIMARY KEY,
  course_id       VARCHAR(30) NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  title           VARCHAR(500) NOT NULL,
  description     TEXT,
  sort_order      INT NOT NULL DEFAULT 0,
  is_free_preview BOOLEAN NOT NULL DEFAULT FALSE,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Topics
CREATE TABLE topics (
  id                  VARCHAR(30) PRIMARY KEY,
  subject_id          VARCHAR(30) NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
  title               VARCHAR(500) NOT NULL,
  description         TEXT,
  sort_order          INT NOT NULL DEFAULT 0,
  material_type       VARCHAR(30) NOT NULL DEFAULT 'mixed',
  is_free_preview     BOOLEAN NOT NULL DEFAULT FALSE,
  is_mandatory        BOOLEAN NOT NULL DEFAULT TRUE,
  est_duration_minutes INT NOT NULL DEFAULT 0,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Materials
CREATE TABLE materials (
  id          VARCHAR(30) PRIMARY KEY,
  topic_id    VARCHAR(30) NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  type        VARCHAR(30) NOT NULL,
  sort_order  INT NOT NULL DEFAULT 0,
  ref_id      VARCHAR(30),
  metadata    JSONB NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Videos
CREATE TABLE videos (
  id              VARCHAR(30) PRIMARY KEY,
  title           VARCHAR(500) NOT NULL,
  description     TEXT,
  uploader_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  status          VARCHAR(30) NOT NULL DEFAULT 'processing',
  duration_seconds INT NOT NULL DEFAULT 0,
  file_size_bytes BIGINT NOT NULL DEFAULT 0,
  original_url    TEXT,
  qualities       JSONB NOT NULL DEFAULT '{}',
  thumbnail_url   TEXT,
  chapters        JSONB NOT NULL DEFAULT '[]',
  subtitles       JSONB NOT NULL DEFAULT '[]',
  transcript_url  TEXT,
  total_views     INT NOT NULL DEFAULT 0,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enrollments
CREATE TABLE enrollments (
  id              VARCHAR(30) PRIMARY KEY,
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  course_id       VARCHAR(30) NOT NULL REFERENCES courses(id),
  progress_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
  enrolled_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_accessed_at TIMESTAMPTZ,
  completed_at    TIMESTAMPTZ,
  UNIQUE(user_id, course_id)
);

-- Topic Progress
CREATE TABLE topic_progress (
  id                  VARCHAR(30) PRIMARY KEY,
  user_id             VARCHAR(30) NOT NULL REFERENCES users(id),
  topic_id            VARCHAR(30) NOT NULL REFERENCES topics(id),
  enrollment_id       VARCHAR(30) NOT NULL REFERENCES enrollments(id),
  is_completed        BOOLEAN NOT NULL DEFAULT FALSE,
  completed_at        TIMESTAMPTZ,
  video_watch_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
  video_last_pos_sec  INT NOT NULL DEFAULT 0,
  article_read        BOOLEAN NOT NULL DEFAULT FALSE,
  quiz_passed         BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id, topic_id)
);

-- Watch Sessions
CREATE TABLE watch_sessions (
  id                  VARCHAR(30) PRIMARY KEY,
  user_id             VARCHAR(30) NOT NULL REFERENCES users(id),
  video_id            VARCHAR(30) NOT NULL REFERENCES videos(id),
  topic_id            VARCHAR(30) REFERENCES topics(id),
  quality             VARCHAR(10) NOT NULL DEFAULT '720p',
  device              VARCHAR(30),
  watched_seconds     INT NOT NULL DEFAULT 0,
  total_seconds       INT NOT NULL DEFAULT 0,
  is_completed        BOOLEAN NOT NULL DEFAULT FALSE,
  started_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Quizzes
CREATE TABLE quizzes (
  id                  VARCHAR(30) PRIMARY KEY,
  topic_id            VARCHAR(30) NOT NULL REFERENCES topics(id),
  title               VARCHAR(500) NOT NULL,
  description         TEXT,
  instructions        TEXT,
  time_limit_minutes  INT NOT NULL DEFAULT 0,
  passing_score       INT NOT NULL DEFAULT 70,
  max_attempts        INT NOT NULL DEFAULT -1,
  shuffle_questions   BOOLEAN NOT NULL DEFAULT FALSE,
  shuffle_options     BOOLEAN NOT NULL DEFAULT FALSE,
  show_correct_answers VARCHAR(30) NOT NULL DEFAULT 'after_submission',
  show_explanations   BOOLEAN NOT NULL DEFAULT TRUE,
  required_to_advance BOOLEAN NOT NULL DEFAULT FALSE,
  is_proctored        BOOLEAN NOT NULL DEFAULT FALSE,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Questions
CREATE TABLE questions (
  id          VARCHAR(30) PRIMARY KEY,
  quiz_id     VARCHAR(30) NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  type        VARCHAR(30) NOT NULL,
  content     JSONB NOT NULL,
  options     JSONB,
  correct_answer JSONB,
  explanation TEXT,
  points      INT NOT NULL DEFAULT 10,
  difficulty  VARCHAR(20) NOT NULL DEFAULT 'medium',
  sort_order  INT NOT NULL DEFAULT 0,
  tags        TEXT[] NOT NULL DEFAULT '{}',
  time_limit_seconds INT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Quiz Attempts
CREATE TABLE quiz_attempts (
  id              VARCHAR(30) PRIMARY KEY,
  quiz_id         VARCHAR(30) NOT NULL REFERENCES quizzes(id),
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  attempt_number  INT NOT NULL DEFAULT 1,
  status          VARCHAR(30) NOT NULL DEFAULT 'in_progress',
  score           NUMERIC(8,2),
  max_score       NUMERIC(8,2),
  percentage      NUMERIC(5,2),
  passed          BOOLEAN,
  time_spent_seconds INT,
  grading_status  VARCHAR(30) NOT NULL DEFAULT 'auto_graded',
  started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  submitted_at    TIMESTAMPTZ,
  expires_at      TIMESTAMPTZ
);

-- Answers
CREATE TABLE answers (
  id              VARCHAR(30) PRIMARY KEY,
  attempt_id      VARCHAR(30) NOT NULL REFERENCES quiz_attempts(id),
  question_id     VARCHAR(30) NOT NULL REFERENCES questions(id),
  answer          JSONB NOT NULL,
  is_correct      BOOLEAN,
  points_earned   NUMERIC(8,2) NOT NULL DEFAULT 0,
  points_max      NUMERIC(8,2) NOT NULL DEFAULT 0,
  feedback        TEXT,
  time_spent_sec  INT,
  graded_by       VARCHAR(30) REFERENCES users(id),
  graded_at       TIMESTAMPTZ
);

-- Assignments
CREATE TABLE assignments (
  id              VARCHAR(30) PRIMARY KEY,
  topic_id        VARCHAR(30) NOT NULL REFERENCES topics(id),
  title           VARCHAR(500) NOT NULL,
  description     TEXT,
  instructions    TEXT,
  due_date        TIMESTAMPTZ,
  max_score       INT NOT NULL DEFAULT 100,
  passing_score   INT NOT NULL DEFAULT 70,
  submission_types JSONB NOT NULL DEFAULT '["file_upload"]',
  allowed_file_types TEXT[],
  max_file_size_mb INT NOT NULL DEFAULT 50,
  max_files       INT NOT NULL DEFAULT 3,
  allow_late      BOOLEAN NOT NULL DEFAULT FALSE,
  late_penalty_percent_per_day NUMERIC(5,2) NOT NULL DEFAULT 0,
  rubric          JSONB NOT NULL DEFAULT '[]',
  required_to_advance BOOLEAN NOT NULL DEFAULT FALSE,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Assignment Submissions
CREATE TABLE assignment_submissions (
  id              VARCHAR(30) PRIMARY KEY,
  assignment_id   VARCHAR(30) NOT NULL REFERENCES assignments(id),
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  text_response   TEXT,
  url             TEXT,
  files           JSONB NOT NULL DEFAULT '[]',
  status          VARCHAR(30) NOT NULL DEFAULT 'submitted',
  is_late         BOOLEAN NOT NULL DEFAULT FALSE,
  late_hours      INT NOT NULL DEFAULT 0,
  penalty_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
  score           NUMERIC(8,2),
  max_score       INT,
  rubric_scores   JSONB,
  feedback        TEXT,
  graded_by       VARCHAR(30) REFERENCES users(id),
  graded_at       TIMESTAMPTZ,
  submitted_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(assignment_id, user_id)
);

-- Certificates
CREATE TABLE certificates (
  id              VARCHAR(30) PRIMARY KEY,
  certificate_number VARCHAR(50) UNIQUE NOT NULL,
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  course_id       VARCHAR(30) NOT NULL REFERENCES courses(id),
  template_id     VARCHAR(30),
  score           NUMERIC(5,2),
  grade           VARCHAR(5),
  pdf_url         TEXT,
  image_url       TEXT,
  issued_by       VARCHAR(30) REFERENCES users(id),
  issued_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at      TIMESTAMPTZ,
  revoked_at      TIMESTAMPTZ,
  revoke_reason   TEXT,
  UNIQUE(user_id, course_id)
);

-- Comments
CREATE TABLE comments (
  id          VARCHAR(30) PRIMARY KEY,
  topic_id    VARCHAR(30) NOT NULL REFERENCES topics(id),
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  parent_id   VARCHAR(30) REFERENCES comments(id),
  content     TEXT NOT NULL,
  timestamp_seconds INT,
  is_pinned   BOOLEAN NOT NULL DEFAULT FALSE,
  is_deleted  BOOLEAN NOT NULL DEFAULT FALSE,
  like_count  INT NOT NULL DEFAULT 0,
  reply_count INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Likes
CREATE TABLE likes (
  id              VARCHAR(30) PRIMARY KEY,
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  resource_type   VARCHAR(30) NOT NULL,
  resource_id     VARCHAR(30) NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id, resource_type, resource_id)
);

-- Bookmarks
CREATE TABLE bookmarks (
  id              VARCHAR(30) PRIMARY KEY,
  user_id         VARCHAR(30) NOT NULL REFERENCES users(id),
  resource_type   VARCHAR(30) NOT NULL,
  resource_id     VARCHAR(30) NOT NULL,
  note            TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id, resource_type, resource_id)
);

-- Reviews
CREATE TABLE reviews (
  id          VARCHAR(30) PRIMARY KEY,
  course_id   VARCHAR(30) NOT NULL REFERENCES courses(id),
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  rating      INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
  title       VARCHAR(255),
  body        TEXT,
  pros        TEXT[],
  cons        TEXT[],
  helpful_count INT NOT NULL DEFAULT 0,
  is_verified_purchase BOOLEAN NOT NULL DEFAULT FALSE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(course_id, user_id)
);

-- Notifications
CREATE TABLE notifications (
  id          VARCHAR(30) PRIMARY KEY,
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  type        VARCHAR(50) NOT NULL,
  title       VARCHAR(255) NOT NULL,
  body        TEXT NOT NULL,
  data        JSONB NOT NULL DEFAULT '{}',
  action_url  TEXT,
  is_read     BOOLEAN NOT NULL DEFAULT FALSE,
  read_at     TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Badges
CREATE TABLE badges (
  id          VARCHAR(30) PRIMARY KEY,
  name        VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,
  icon_url    TEXT NOT NULL,
  xp_reward   INT NOT NULL DEFAULT 0,
  criteria    JSONB NOT NULL,
  rarity      VARCHAR(20) NOT NULL DEFAULT 'common',
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- User Badges
CREATE TABLE user_badges (
  id          VARCHAR(30) PRIMARY KEY,
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  badge_id    VARCHAR(30) NOT NULL REFERENCES badges(id),
  earned_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id, badge_id)
);

-- XP History
CREATE TABLE xp_history (
  id          VARCHAR(30) PRIMARY KEY,
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  xp          INT NOT NULL,
  source      VARCHAR(50) NOT NULL,
  description TEXT NOT NULL,
  ref_id      VARCHAR(30),
  earned_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Leaderboard (materialized / cached via Redis)
CREATE TABLE leaderboard_snapshots (
  id          BIGSERIAL PRIMARY KEY,
  type        VARCHAR(30) NOT NULL,
  period      VARCHAR(30) NOT NULL,
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  score       BIGINT NOT NULL DEFAULT 0,
  rank        INT NOT NULL,
  computed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Reports
CREATE TABLE reports (
  id              VARCHAR(30) PRIMARY KEY,
  reporter_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  resource_type   VARCHAR(30) NOT NULL,
  resource_id     VARCHAR(30) NOT NULL,
  reason          VARCHAR(50) NOT NULL,
  description     TEXT,
  status          VARCHAR(30) NOT NULL DEFAULT 'pending',
  resolved_by     VARCHAR(30) REFERENCES users(id),
  resolution_note TEXT,
  resolved_at     TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Audit Log
CREATE TABLE audit_log (
  id          BIGSERIAL PRIMARY KEY,
  actor_id    VARCHAR(30) NOT NULL,
  actor_role  VARCHAR(30) NOT NULL,
  action      VARCHAR(100) NOT NULL,
  resource_type VARCHAR(50),
  resource_id VARCHAR(30),
  metadata    JSONB NOT NULL DEFAULT '{}',
  ip          VARCHAR(45),
  user_agent  TEXT,
  timestamp   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Webhooks
CREATE TABLE webhooks (
  id          VARCHAR(30) PRIMARY KEY,
  url         TEXT NOT NULL,
  secret      VARCHAR(255) NOT NULL,
  events      TEXT[] NOT NULL DEFAULT '{}',
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_by  VARCHAR(30) NOT NULL REFERENCES users(id),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Sessions
CREATE TABLE user_sessions (
  id          VARCHAR(30) PRIMARY KEY,
  user_id     VARCHAR(30) NOT NULL REFERENCES users(id),
  refresh_token_hash VARCHAR(255) NOT NULL,
  device_id   VARCHAR(255),
  platform    VARCHAR(30),
  user_agent  TEXT,
  ip          VARCHAR(45),
  last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## Appendix A — Redis Key Patterns

```
# Auth
session:{session_id}                    → session data, TTL = refresh token expiry
blacklist:token:{jti}                   → revoked token, TTL = remaining token expiry

# Rate Limiting
ratelimit:login:{ip}                    → login attempt count
ratelimit:api:{user_id}                 → per-user API rate limit

# Progress (fast read/write, sync to DB periodically)
progress:video:{user_id}:{video_id}    → {position, percent, updated_at}
progress:course:{user_id}:{course_id}  → {percent, updated_at}

# Leaderboard
leaderboard:xp:all_time                → sorted set {user_id: xp}
leaderboard:xp:monthly:{yyyy-mm}       → sorted set {user_id: xp}
leaderboard:course:{course_id}:score   → sorted set {user_id: score}

# Cache
cache:course:{course_id}               → course object, TTL = 5min
cache:categories                       → categories list, TTL = 1hr
cache:packages                         → packages list, TTL = 30min
cache:dashboard:admin                  → admin stats, TTL = 5min

# Streaks
streak:{user_id}                       → {current, last_date, longest}

# Quiz
quiz_attempt:{attempt_id}              → {answers, start_time, ...}, TTL = time_limit + 5min
```

---

## Appendix B — Rate Limits

| Endpoint | Limit |
|---|---|
| POST /auth/login | 5 requests / 15 min per IP |
| POST /auth/forgot-password | 3 requests / 1 hr per email |
| GET /search | 60 requests / min per user |
| POST /videos/upload | 10 uploads / hr per user |
| General API | 300 requests / min per user |
| Admin API | 600 requests / min |

---

## Appendix C — Pagination Standard

All list endpoints follow cursor or page-based pagination:

```json
{
  "pagination": {
    "page": 1,
    "per_page": 20,
    "total": 1540,
    "total_pages": 77,
    "has_next": true,
    "has_prev": false
  }
}
```

---

## Appendix D — Webhook Event Reference

| Event | Description |
|---|---|
| `user.registered` | New user registration |
| `user.enrolled` | User enrolled in course |
| `user.banned` | User account banned |
| `course.published` | Course published |
| `course.completed` | Student completed a course |
| `quiz.passed` | Student passed a quiz |
| `quiz.failed` | Student failed a quiz |
| `assignment.submitted` | Assignment submitted |
| `assignment.graded` | Assignment graded by instructor |
| `certificate.issued` | Certificate issued |
| `payment.succeeded` | Payment successful |
| `payment.failed` | Payment failed |
| `subscription.created` | New subscription created |
| `subscription.renewed` | Subscription auto-renewed |
| `subscription.cancelled` | Subscription cancelled |
| `subscription.expired` | Subscription expired |

---

*Document Version: 1.0.0 | Generated: 2025-04-17 | Enterprise LMS API Specification*