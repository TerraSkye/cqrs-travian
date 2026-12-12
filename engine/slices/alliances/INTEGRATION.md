# Alliances and the Embassy: what the integrator wires up

The alliance port registers nothing itself. It adds eight command slices
(`create_alliance`, `invite_to_alliance`, `respond_to_invitation`,
`leave_alliance`, `kick_member`, `change_member_role`,
`update_alliance_description`, `change_diplomacy`), their shared fold
`engine/slices/alliances/aggregate`, two read models (`alliances`,
`player_alliance`), the ui components `engine/slices/alliances/ui` and the
screen `screens/allianz`. It extends the eleven `Alliance*` events with
fields only and adds `AllianceRenamed`. Add the following to
`engine/setup.go`, `screens/build` and `screens/layout`; nothing else
changes.

## 1. Command handlers (`Setup.RegisterCommandHandlers`)

```go
cqrs.Register(commandBus, create_alliance.NewCommandHandler(eventStore))                      // create_alliance.Command
cqrs.Register(commandBus, invite_to_alliance.NewCommandHandler(eventStore))                   // invite_to_alliance.Command
cqrs.Register(commandBus, invite_to_alliance.NewWithdrawCommandHandler(eventStore))           // invite_to_alliance.WithdrawCommand
cqrs.Register(commandBus, respond_to_invitation.NewAcceptCommandHandler(eventStore))          // respond_to_invitation.AcceptCommand
cqrs.Register(commandBus, respond_to_invitation.NewDeclineCommandHandler(eventStore))         // respond_to_invitation.DeclineCommand
cqrs.Register(commandBus, leave_alliance.NewCommandHandler(eventStore))                       // leave_alliance.Command
cqrs.Register(commandBus, kick_member.NewCommandHandler(eventStore))                          // kick_member.Command
cqrs.Register(commandBus, change_member_role.NewCommandHandler(eventStore))                   // change_member_role.Command
cqrs.Register(commandBus, update_alliance_description.NewCommandHandler(eventStore))          // update_alliance_description.Command
cqrs.Register(commandBus, update_alliance_description.NewRenameCommandHandler(eventStore))    // update_alliance_description.RenameCommand
cqrs.Register(commandBus, change_diplomacy.NewOfferCommandHandler(eventStore))                // change_diplomacy.OfferCommand
cqrs.Register(commandBus, change_diplomacy.NewRespondCommandHandler(eventStore))              // change_diplomacy.RespondCommand
cqrs.Register(commandBus, change_diplomacy.NewCancelCommandHandler(eventStore))               // change_diplomacy.CancelCommand
```

Imports: `"cqrs-travian/engine/slices/<each of the eight>"`.

## 2. Projections (`Setup.RegisterProjectors`)

```go
s.runProjection(alliances.NewProjection())        // "alliances"
s.runProjection(player_alliance.NewProjection())  // "player_alliance"
```

Both have a `Reset`, a mutex and a `WaitForProjection` in their queries,
so the dashboard rebuilds them. `alliances` also folds `PlayerJoinedWorld`,
`VillageCreated` and the `Building*` events for usernames, population per
member and the Embassy levels.

## 3. Query handlers (`Setup.RegisterQueryHandlers`)

```go
cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleQuery)            // alliances.Query            → one alliance in full
cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleByTagQuery)       // alliances.ByTagQuery       → an alliance by tag (Database::getAllianceID)
cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleListQuery)        // alliances.ListQuery        → the world's ranking, tags/names in use, count
cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleInvitationsQuery) // alliances.InvitationsQuery → a player's pending invitations
cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandlePlayerQuery)      // alliances.PlayerQuery      → a username in a world → player, alliance, Embassy
cqrs.RegisterQueryHandlerFunc(queryBus, player_alliance.HandleQuery)      // player_alliance.Query      → a player's alliance, permission bits, title, leader
```

`queryBus.Validate()` fails until all six are registered; the screen asks
for every one of them (and for `battle_reports.Query`, already registered,
for the attacks tab).

## 4. Screen (`Setup.RegisterScreens`)

```go
allianz.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
```

Import `"cqrs-travian/screens/allianz"`. Routes under `/{worldId}`:

- `GET /allianz` — overview; `?s=3` attacks, `?s=4` news, `?s=5` options;
  `?aid=<alliance>` another alliance's overview; `?a=3&d=<invitation>`
  accept and `?a=2&d=<invitation>` refuse (the Embassy page's links, as
  `build.php?id=&a=3&d=` was); `?o=4&s=5&d=<invitation>` deletes one of
  the alliance's invitations (invite.tpl's del link). Without an alliance
  the page is the Embassy body (found / join tables).
- `POST /allianz` — the option forms with the legacy `s=5`, `o=` and `a=`
  values: 1 assign position, 2 kick, 3 description, 4 invite, 6
  diplomacy offer, 11 quit, 100 change name, 101 cancel own offer, 102
  deny / 103 accept a foreign offer, 104 end a relationship.
- `POST /allianz/found` — the Embassy's found-alliance form (`ally1` tag,
  `ally2` name).

The top navigation has no alliance link in the legacy either (the
Embassy and the profile led there); `screens/layout` may add one later.

## 5. Embassy building page (`engine/slices/village_overview/ui` or `screens/build`)

`Templates/Build/18.tpl` shows, under the Embassy's heading and
description, the found form (level ≥ 3, no alliance), the alliance info
(member) or the join table with the invitations (level ≥ 1). The
component is ready:

```go
import alliancesui "cqrs-travian/engine/slices/alliances/ui"

// in BuildingDetails, next to the Residence / Town Hall sections:
if s.Type == support.Embassy && s.Level >= 1 {
	@alliancesui.Embassy(worldPath, s.Level, d.Alliance, d.Invitations, nil, nil)
}
```

`d.Alliance` is `*alliances.Alliance` (nil without one) and
`d.Invitations` is `[]alliances.PlayerInvitation`; the build page's
`load` gets them from `player_alliance.Query{PlayerID}` →
`alliances.Query{AllianceID}` and `alliances.InvitationsQuery{PlayerID}`.
The form posts to `/allianz/found`; errors come back on the allianz
page's own copy of the Embassy body (the build page's `Error` field can
take over once it composes the component). Until the build page is
changed, `GET /allianz` serves the same body for a player without an
alliance.

## 6. Statistics page: alliance cell and alliance ranking

`alliances.ListQuery{WorldID}` returns `[]Summary{AllianceID, Tag, Name,
Members, Points, Average, Rank}` by points, which is
`Templates/Alliance/alliance.tpl` ("The largest alliances": rank, tag,
players, average, points). The per-player alliance cell of the player
ranking is `player_alliance.Query{PlayerID}.AllianceID` → `alliances.Query`
for the tag (or a `ByTagQuery`-less lookup through `ListQuery`).

## 7. Map tile page: the alliance row

`screens/karte_detail/template.templ:89` renders `<tr><th>Alliance</th><td>-</td></tr>`.
With the village owner's PlayerID (`world_map.TileReadModel` has the
owner's name; `village_overview.Query{VillageID}` gives `PlayerID`), ask
`player_alliance.Query{PlayerID}` and show `alliances.Query{AllianceID}.Data.Tag`
linked to `/allianz?aid=<AllianceID>` (vilview.tpl linked
`allianz.php?aid=`).

## 8. Welcome message `%ALLI%`

`Message::sendWelcome` (Message.php:581-591) replaced `%ALLI%` with
`Database::countAlli()`. The welcome_message processor (messages slice)
can side-load `alliances.ListQuery{WorldID}.Count` into
`send_message.SendIGMCommand` / the welcome text.

## 9. Alliance circulars (IGMSent.AllianceID)

`Templates/Alliance/changepos.tpl:75-76` grants opt7 "IGMs to every
alliance member" (`support.PermCircular`). The messages page can offer a
"to the alliance" checkbox when `player_alliance.Query{PlayerID}
.Permissions.Has(support.PermCircular)` and fan one `IGMSent` per member
out of `alliances.Query{AllianceID}.Data.Members`, with `AllianceID` set
on each (massmessage.php:406-407 did the same from the users table).

The legacy also sent IGMs on an invitation ("Invitation to Alliance",
Alliance.php:247-259) and to an elected founder (Alliance.php:555-566);
a processor on `AllianceInvitationSent` and on `AllianceMemberLeft` with
`NewLeaderID` can send them through `send_message.SendIGMCommand`.

## 10. Bonus hooks in the source

There are none for culture points, production or combat: the T3.6
alliance affects reinforcements only socially. The legacy did keep
alliance attack/defence points (`alidata.aap/adp`, `modifyPointsAlly`)
for the statistics; a `battle_resolved` fold in a statistics read model
can sum `BattleResolved` per alliance through `player_alliance`.

## 11. Debug console (`Setup.RegisterDebug`)

```go
debug_console2.RegisterCommand(registry, "create_alliance.Command", create_alliance.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "invite_to_alliance.Command", invite_to_alliance.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "respond_to_invitation.AcceptCommand", respond_to_invitation.NewAcceptCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "leave_alliance.Command", leave_alliance.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "kick_member.Command", kick_member.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "change_member_role.Command", change_member_role.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "update_alliance_description.Command", update_alliance_description.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "change_diplomacy.OfferCommand", change_diplomacy.NewOfferCommandHandler(eventStore))
```

## Side-loaded values, for anyone else sending these commands

| Command | Side-loaded from |
| --- | --- |
| `create_alliance.Command.EmbassyLevel` | the active village's Embassy (`village_overview`) |
| `.MemberOfAllianceID` | `player_alliance.Query` |
| `.TagTaken / .NameTaken` | `alliances.ListQuery` Tags / Names |
| `invite_to_alliance.Command.InviteeID / .InviteeAllianceID` | `alliances.PlayerQuery` |
| `respond_to_invitation.AcceptCommand.MaxMembers` | `alliances.Query.Data.MaxMembers` (leader's Embassy capacity) |
| `.EmbassyLevel / .MemberOfAllianceID` | as create |
| `leave_alliance.Command.NewFounderEmbassyLevel` | `alliances.Query.Data.Member(id).EmbassyLevel` |
| `kick_member.Command.SuccessorID` | `alliances.Query.Data.Successor(kicked)` |
| `change_diplomacy.OfferCommand.TargetAllianceID` | `alliances.ByTagQuery` |
| `.AlreadyRelated / .OffersMade / .OffersReceived` | `alliances.Query.Data.RelatedTo / OffersMade / OffersReceived` |
| `change_diplomacy.RespondCommand.ProposerAllianceID / .Type` | `alliances.Query.Data.ForeignOffers()` |
| every `CurrentTick` | `village_overview.Village.CurrentTick` |
