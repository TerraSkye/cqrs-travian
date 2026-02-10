/*
Package verify_user_account handles email verification for user accounts.

# User Story

As a registered user,
I want to verify my email address using the token sent to me,
So that I can activate my account and join the game world.

# Acceptance Criteria

- User provides their username and verification token
- Token must match the one generated during registration
- Account is marked as verified upon successful validation
- User can only verify once

# Business Rules

1. Account Existence
  - User account must exist (UserAccountCreatedEvent received)
  - Cannot verify a non-existent account

2. Token Validity
  - A verification token must have been generated
  - Provided token must match the stored token

3. Single Verification
  - Account can only be verified once
  - Already verified accounts cannot be re-verified

# Events

Input Events (evolve):
- UserAccountCreatedEvent: Account exists
- UserAccountVerificationTokenCreatedEvent: Token was generated
- UserAccountVerifiedEvent: Account already verified

Output Events (decide):
- UserAccountVerifiedEvent: Emitted when verification succeeds

# Errors

- ErrAccountNotFound: No account exists for this username
- ErrNoVerificationToken: No verification token was generated
- ErrInvalidToken: Provided token does not match
- ErrAlreadyVerified: Account has already been verified
*/
package verify_user_account
