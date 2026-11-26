// Package accounts_by_email keeps the lookup of accounts by (world, email)
// for trusted external logins such as Discord, which verify the email
// themselves: UserAccountCreated adds the account, UserAccountVerified
// marks it verified, WorldEnded forgets the world's accounts.
package accounts_by_email
