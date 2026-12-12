/*
Package messages keeps each player's message boxes, as nachrichten.php
showed them: the inbox (what others and the system sent the player, without
what the player deleted from it), the sent list (without what the player
deleted from it), the unread count for the "(new)" marks and the header
icon, and the sender's recent sends for the flood rule. Usernames come from
PlayerJoinedWorld, which also makes the read model the lookup of a
recipient by name (PlayerQuery), matched without regard to case as the
legacy MySQL collation did.

# Events Consumed

  - PlayerJoinedWorld: the player's name, for the boxes and the lookup
  - MessageSent, IGMSent: a new message in the recipient's inbox and (for
    a player's message) the sender's sent list
  - MessageRead: the "(new)" / "(unread)" mark goes
  - MessageDeleted: the message leaves the deleting player's list; a
    recipient's delete also counts as read
  - Tick: the world's clock, for SentLastMinute
  - WorldEnded: the world's messages and players are dropped
*/
package messages
