/*
Package verified_users_to_join is a todo list: the verified users that have not joined their world yet.

The join_verified_users processor works it off. An item is due when always.

# Events Consumed

  - UserAccountVerified adds a user
  - PlayerJoinedWorld removes them
  - WorldEnded removes every item of that world
*/
package verified_users_to_join
