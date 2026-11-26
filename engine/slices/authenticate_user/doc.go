/*
Package authenticate_user handles a returning player logging in to a world
with their username and password.

# User Story

As a returning player,
I want to log in with my username and password,
So that I can continue playing on a world I've already registered on.

# Acceptance Criteria

  - Username and password must match a previously created account on this world
  - The account must be verified before login succeeds
  - Non-existent username and wrong password are indistinguishable to the caller
    (both return ErrInvalidCredentials), to avoid a username-enumeration oracle

# Events

Input Events (evolve):
- UserAccountCreated: records the account's stored password
- UserAccountVerified: marks the account as verified

Output Events (decide):
- PlayerLoggedIn: records a successful authentication

# Errors

- ErrInvalidCredentials: username does not exist, or password does not match
- ErrAccountNotVerified: credentials matched, but the account is not yet verified

# Known limitation

Passwords are compared and stored in plaintext (UserAccountCreated.Password),
matching create_user_account's existing storage — this slice does not
introduce hashing on its own, since doing so here without also changing
create_user_account would make stored and compared values disagree. Hashing
should be added to both slices together if this project moves toward
production-grade credential storage.
*/
package authenticate_user
