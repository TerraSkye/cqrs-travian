/*
Package create_user_account handles user registration.

# User Story

As a new user,
I want to create an account with my credentials,
So that I can join game worlds and start playing.

# Acceptance Criteria

- User provides username, email, password, tribe, and quadrant
- Account is created in pending verification state
- Username must be unique within the world
- Email must be unique within the world
- Tribe selection is stored for later use when joining
- Quadrant preference is stored for spawn location
- A verification token event is emitted for email confirmation

# Business Rules

1. Username Uniqueness
  - Username must be unique within the world
  - Cannot register with an existing username

2. Email Uniqueness
  - Email must be unique within the world
  - Cannot register with an existing email

3. Username Format
  - Must be between 3 and 20 characters
  - Only alphanumeric characters and underscores allowed

4. Email Format
  - Must be a valid email format
  - Contains @ symbol and domain

5. Password Requirements
  - Must be at least 8 characters
  - Should be stored securely (hashed)

6. Tribe Selection
  - Must be a valid tribe: Roman, Gaul, or Teuton
  - Determines units and abilities when player joins

7. Quadrant Selection
  - Must be a valid quadrant: NW, NE, SW, SE
  - Determines spawn area when player joins

# Events

Input Events (evolve):
- UserAccountCreatedEvent: Marks username/email as taken

Output Events (decide):
- UserAccountCreatedEvent: Emitted when account is created
- UserAccountVerificationTokenCreatedEvent: Emitted for email verification

# Errors

- ErrUsernameAlreadyExists: Username is already registered
- ErrEmailAlreadyExists: Email is already registered
- ErrInvalidUsername: Username format is invalid
- ErrInvalidEmail: Email format is invalid
- ErrPasswordTooShort: Password does not meet minimum length
- ErrInvalidTribe: Tribe selection is not valid
- ErrInvalidQuadrant: Quadrant selection is not valid
*/
package create_user_account
