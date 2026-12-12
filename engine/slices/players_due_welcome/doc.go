/*
Package players_due_welcome is a todo list: the players that joined a world
and have not been sent the welcome message yet (Message::sendWelcome, which
Account::generateBase sent on activation). The welcome_message processor
works it off. An item is due as soon as it is listed.

# Events Consumed

  - WorldCreated keeps the world's name and when it started, for the text
  - PlayerJoinedWorld adds the player, with the world's player count so far
  - IGMSent with the player's WelcomeMessageID removes them
  - Tick keeps the world's clock, for SentAtTick
  - WorldEnded removes every item of that world
*/
package players_due_welcome
