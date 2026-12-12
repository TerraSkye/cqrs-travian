# Messages: what the integrator wires up

The messaging port (`send_message`, `messages`, `players_due_welcome`,
`welcome_message`, `screens/messages`) registers nothing itself. Add the
following to `engine/setup.go` and `screens/layout`; nothing else changes.

## 1. Command handlers (`Setup.RegisterCommandHandlers`)

```go
cqrs.Register(commandBus, send_message.NewCommandHandler(eventStore))        // send_message.Command
cqrs.Register(commandBus, send_message.NewReadCommandHandler(eventStore))    // send_message.ReadCommand
cqrs.Register(commandBus, send_message.NewDeleteCommandHandler(eventStore))  // send_message.DeleteCommand
cqrs.Register(commandBus, send_message.NewSendIGMCommandHandler(eventStore)) // send_message.SendIGMCommand
```

Import `"cqrs-travian/engine/slices/send_message"`.

## 2. Projection (`Setup.RegisterProjectors`)

```go
s.runProjection(messages.NewProjection())
```

Import `"cqrs-travian/engine/slices/messages"`. The projection is named
`messages.ProjectionName` ("messages"); it has a `Reset`, so the dashboard
can rebuild it.

## 3. Query handlers (`Setup.RegisterQueryHandlers`)

```go
cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleQuery)        // messages.Query        → a player's inbox, sent list, unread count
cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleMessageQuery) // messages.MessageQuery → one message as a player sees it
cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandlePlayerQuery)  // messages.PlayerQuery  → a username in a world → PlayerID
```

`queryBus.Validate()` fails until all three are registered, since the
screen asks for them.

## 4. Welcome IGM automation (`Setup.RegisterAutomations`)

```go
{
	list := players_due_welcome.NewTodoList()
	todoList := s.runProjection(players_due_welcome.NewProjection(list))
	runAutomation(s, welcome_message.NewAutomation(list, todoList, commandBus))
}
```

Imports: `"cqrs-travian/engine/slices/players_due_welcome"` and
`"cqrs-travian/engine/processors/welcome_message"`. Every player that
joins a world is then sent the "Useful tips & information" message from
"Support" once (`send_message.WelcomeMessageID(playerID)`), as
`Message::sendWelcome` did on activation. The beginner's protection in
the text is `send_message.DefaultProtectionHours` (72) until the port has
a world setting for it.

## 5. Debug console (`Setup.RegisterDebug`)

```go
debug_console2.RegisterCommand(registry, "send_message.Command", send_message.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "send_message.ReadCommand", send_message.NewReadCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "send_message.DeleteCommand", send_message.NewDeleteCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "send_message.SendIGMCommand", send_message.NewSendIGMCommandHandler(eventStore))

debug_console2.RegisterQuery(registry, "messages.Query", messages.HandleQuery)
debug_console2.RegisterQuery(registry, "messages.MessageQuery", messages.HandleMessageQuery)
debug_console2.RegisterQuery(registry, "messages.PlayerQuery", messages.HandlePlayerQuery)
```

## 6. Screen (`Setup.RegisterScreens`, on the authenticated world router)

```go
messages_screen.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
```

with `messages_screen "cqrs-travian/screens/messages"` (the package is
named `messages`, like the slice; alias one of them). It serves
`GET /{worldId}/nachrichten` (inbox; `?t=1` write, `?t=2` sent, `?id=`
read, `?t=2a&id=` a sent message, `?s=` page offset, `?o=1` oldest first)
and `POST /{worldId}/nachrichten` with the legacy form field `ft`
(`m1` answer, `m2` send, `m3`/`m4` delete the ticked `n1`..`n10`). The
top navigation already links `/{worldId}/nachrichten`.

## 7. Header icon (`screens/layout/layout.templ`, `TopNav`)

`Templates/header.tpl` picked the class of `#n5` from the unread counts:

| unread messages | unread reports | class |
|-----------------|----------------|-------|
| yes             | no             | `i2`  |
| no              | yes            | `i3`  |
| yes             | yes            | `i1`  |
| no              | no             | `i4`  |

`TopNav` hardcodes `i1` today. Give it the two flags, for example
`TopNav(worldPath string, unreadMessages, unreadReports bool)`, and pick
the class as above. The data:

- unread messages: `messages.ReadModel.Unread > 0` from
  `messages.Query{PlayerID}` (`Database::getUnreadMessagesCount`); the
  PlayerID is the active village's `PlayerID`, as `screens/reports` and
  `screens/messages` get it.
- unread reports: `battle_reports` has no read mark yet
  (`ReportRead` exists as an event but nothing emits it); pass `false`
  until it does.

Every screen that renders `TopNav` (dorf1, dorf2, build, karte,
karte_detail, reports, messages) then queries `messages.Query` once per
page, or the layout gets a small helper that does.
