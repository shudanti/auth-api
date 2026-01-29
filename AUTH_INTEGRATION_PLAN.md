# Auth & Identity Integration Plan

This document outlines the architectural plan for integrating `auth-api` with `identity-api`, incorporating user preferences for session management and performance.

## 1. Architectural Overview (Revised)

Based on your feedback, we will adopt the following architecture:

* **`auth-api`**:
  * **Responsibility**: Credentials (Password) validation, Session Management.
  * **Data**: Stores `accounts` (username/password hash) and `refresh_tokens`.
  * **Logic**: Call `identity-api` ONLY at Login to fetch profile/roles. Snapshot these roles into the `refresh_tokens` table.
* **`identity-api`**:
  * **Responsibility**: Rich User Profile, Role Management.
  * **Data**: Stores user details (name, DOB, etc.) and Roles.

## 2. Integration Pattern

### A. Login Flow (Snapshot Roles)

1. **User** sends `POST /login` to `auth-api`.
2. **`auth-api`** verifies password against its OWN `accounts` table.
3. **`auth-api`** calls `identity-api.GetUser(UserID)` via gRPC.
    * Gets latest Roles and Plan info.
4. **`auth-api`** creates a new session in `refresh_tokens` table.
    * **Crucial Change**: The table will have a `data` column (JSONB).
    * We store the opaque `data` map received from `identity-api` into this column (contains roles, plan, merchant_id, etc.).
5. **`auth-api`** generates Access Token (embedding the `data` map) and returns to user.
    * `auth-api` is **agnostic** to the content of this data.

### B. Refresh Token Flow (Fast)

1. **User** calls `POST /refresh_token`.
2. **`auth-api`** looks up the token in `refresh_tokens` table.
3. **No External Call**: `auth-api` simply reads the `data` column from the database row.
4. **`auth-api`** issues a new Access Token using those stored roles.
    * *Benefit*: Extremely fast, no dependency on `identity-api` uptime.

### C. Role Update Flow (Event Driven)

* **Trigger**: Admin updates a user's role in `identity-api`.
* **Action**: `identity-api` publishes an event (e.g., `user.role.updated`).
* **Reaction**: `auth-api` consumes this event.
  * Finds all active `refresh_tokens` for that UserID.
  * Updates the `data` column in the `refresh_tokens` table with the new data map.
* **Result**: The NEXT time the user refreshes their token, they get the new roles. The immediate Access Token remains valid until expiry (short-lived).

## 3. Addressing Your Specific Idea

> "My idea is call identity api when create refresh token, then save role data in the refresh_token table... When get access token from refresh, just get role data from refresh token table. And when the role change, update the refresh token table. Is it work?"

**Yes, this works excellently.** It is a robust **"Server-Side Session"** pattern.

* **Performance**: High. Refreshing is a local DB lookup.
* **Reliability**: High. `auth-api` can issue tokens even if `identity-api` is down (as long as the user is already logged in).
* **Consistency**: Handled via the event update mechanism you described.

## 4. Implementation Steps (Go)

1. **Database Updates (`refresh_tokens`)**:
    * Add `data` column (JSONB) to `refresh_tokens` table in `auth-api`.
    * Run `goose` migration.
2. **DTO Updates**:
    * Update `RefreshToken` entity model to include this new field.
3. **Logic Update (`Login` / `GenerateToken`)**:
    * Call `identity-api` client at login.
    * Save returned roles into the new DB column.
4. **Logic Update (`RefreshToken`)**:
    * Remove external `identity-api` call.
    * Read roles from the loaded `RefreshToken` entity.
5. **Event Handler (Future)**:
    * Implement Jetstream consumer to listen for `UserRoleUpdated` and run `UPDATE refresh_tokens SET data = ... WHERE user_id = ...`.
