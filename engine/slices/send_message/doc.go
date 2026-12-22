/*
Package send_message is the write side of the in-game messages
(nachrichten.php): a player sends another player a message, the recipient
reads it, either side deletes it from their list, and the system sends a
player an IGM such as the welcome message.

# User Story

As a player I write a message to another player of my world by their
username, see it in my sent list (marked "(unread)" until they open it),
read what others sent me in my inbox (marked "(new)" until I open it), and
delete messages from my inbox or my sent list without touching the other
side's copy. When I join a world the system welcomes me with a message
from "Support".

# Aggregate

Each message is its own stream, named by MessageID: the events already
name it as their aggregate, a message's life (sent, read, deleted by each
side) is short and self-contained, and the alternatives are worse. The
world stream (where PlayerJoinedWorld lives, as session.SwitchActiveVillage
uses it to resolve usernames) also carries one Tick per second, so folding
it for every message would replay the whole world's clock; a player stream
would have to hold the recipient's reads and deletes next to the sender's
sends. What the message stream cannot know is side-loaded by the page, as
CurrentTick and Distance are elsewhere: the recipient's PlayerID (resolved
from the username by messages.PlayerQuery) and how many messages the
sender sent in the last minute (messages.ReadModel.SentLastMinute).

# Business Rules

 1. The recipient is looked up by username in the same world
    (Message::sendMessage: getUserField($recieve, "id", 1)); the name is
    matched without regard to case, as the legacy MySQL collation did. An
    unknown name is refused (ErrNoRecipient, USR_NT_FOUND "Name does not
    exist.", en.php:67) — the original inserted a message nobody would ever
    see (Database.php:884-887 even turned an empty name into "Multihunter").
 2. Flooding: a sender who sent more than five messages in the last 60
    seconds is refused (Message::sendMessage, "flooding prevention"; the
    port's tick is one real second, FloodWindowTicks).
 3. An empty subject becomes "No subject" (Message::sendMessage; this port
    also trims it, so a subject of spaces counts as empty); the
    subject is at most 35 characters and the recipient name at most 20
    (write.tpl maxlength).
 4. A message may be sent to oneself (removeMessage handles target ==
    owner).
 5. Reading: a message is marked read when its recipient opens it
    (Message::loadMessage, getMessage mode 4, "target IN(uid)"); the
    sender opening a sent message does not mark it, nor does a second
    reading. A player who is neither side cannot read it.
 6. Deleting: the recipient removes it from the inbox (getMessage mode 5:
    deltarget = 1, viewed = 1 — so an unread message counts as read for
    the sender), the sender from the sent list (mode 7: delowner = 1), a
    self-message from both at once (mode 8). A second delete by the same
    side does nothing; a stranger is refused.
 7. The welcome IGM (Message::sendWelcome, sent from Account::generateBase
    once the capital exists): subject WEL_TOPIC "Useful tips &
    information", body GameEngine/Admin/welcome.tpl with %USER%, %START%,
    %TIME%, %PLAYERS%, %ALLI%, %SERVER_NAME% and %PROTECTION% filled in,
    from user id 1 "Support"; %ALLI% stays 0 until alliances exist. It is
    sent once per player
    (WelcomeMessageID). The players_due_welcome todo list and the
    welcome_message processor send it on PlayerJoinedWorld.

Bodies are stored as written; the messages ui renders their BBCode
(GameEngine/BBCode.php: [b] [i] [u], units, resources, smilies) when
shown. Left out on purpose: the [player]/[alliance]/[coor]/[report] tag
numbering and links (their text shows unlinked), the word censor, Plus archive and notes, the address book
and friends list, "send as Support/Multihunter", and the alliance
circular ("[ally]" recipient, sendAMessage) which waits for alliances.

# Events

  - MessageSent (Command)
  - MessageRead (ReadCommand; DeleteCommand by the recipient of an unread
    message)
  - MessageDeleted (DeleteCommand)
  - IGMSent (SendIGMCommand)

# Errors

  - ErrMessageExists: the MessageID is already a message
  - ErrMessageNotFound: no such message
  - ErrNoRecipient: no RecipientID (the username did not resolve)
  - ErrTooManyMessages: more than FloodLimit sent in the last minute
  - ErrSubjectTooLong: more than MaxSubjectLength characters
  - ErrNotParticipant: neither the sender nor the recipient
*/
package send_message
