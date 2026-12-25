# Enterprise LMS Backend — Domain Models, SQL Schema & API Specification

Backend architecture, strongly-typed Go domain models, PostgreSQL migration schema, and full REST API specification for a multi-role, subscription-gated Learning Management System (LMS).

## Overview

This repository defines the core data plane and API contract for an enterprise LMS supporting tiered subscriptions (`FREE`, `BASIC`, `PRO`, `ENTERPRISE`), fine-grained RBAC (`SuperAdmin`, `Admin`, `Instructor`, `Moderator`, `Student`), structured course hierarchies, automated assessments, certificates, community discussions, and administrative moderation.

### Core Domain Hierarchy

```text
User (Multi-Role RBAC)
  ├── Package Subscription (FREE | BASIC | PRO | ENTERPRISE)
  ├── Enrollments ──► Courses ──► Subjects ──► Topics
  │                                              ├── Materials (Video, Article, PDF, Image)
  │                                              ├── Quizzes & Scoring
  │                                              └── Assignments & Grading
  ├── Progress & Leaderboards
  ├── Certificates
  └── Community (Comments, Reactions, Notifications)
```

## Repository Layout

```text
backend/
├── app/
│   └── models/
│       ├── admin.go                    # Admin audit logs, moderation & system configuration
│       ├── assignment_grading_cert.go  # Assignment submissions, rubrics & certificates
│       ├── community.go                # Threaded discussions, reactions & notifications
│       ├── course_content.go           # Courses, subjects, topics & media materials
│       ├── enums.go                    # Strongly-typed domain enums & status codes
│       ├── jsonb.go                    # PostgreSQL JSONB driver.Valuer / sql.Scanner helpers
│       ├── learning.go                 # Enrollment & granular lesson progress tracking
│       ├── package_subscription.go     # Subscription tiers, entitlements & billing state
│       ├── quiz.go                     # Question banks, attempts & automated scoring
│       ├── request.go                  # Validated API request DTOs
│       ├── response.go                 # Standard paginated & error API envelopes
│       └── user.go                     # User accounts, sessions & RBAC mappings
├── migrations/
│   └── final.sql                       # PostgreSQL DDL schema, indexes & relational constraints
└── spec.md                             # Complete 28-section REST API & data contract specification
```

## Database Initialization

```bash
createdb lms_db
psql -d lms_db -f backend/migrations/final.sql
```

## API Specification

See [`backend/spec.md`](backend/spec.md) for the complete 28-section endpoint contract covering authentication, RBAC permissions, package gating, course authoring, quiz/assignment lifecycles, analytics, webhooks, and standardized error codes.
