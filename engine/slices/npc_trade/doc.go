/*
Package npc_trade redistributes a village's stock among the four resources
at the NPC merchant ("1:1 Trade with the NPC merchant", Templates/Plus/3.tpl:429).

# Business Rules (ported from Market::tradeResource and Templates/Build/17_3.tpl)

 1. It costs 3 gold (3.tpl:432; Market.php:350 lets it through at
    gold >= 3; Market.php:358 charges 3).
 2. It needs the Marketplace: the form is the Marketplace's NPC tab
    (build.php?gid=17&t=3, 3.tpl:440; 17_3.tpl:1 sends a player with
    less than 3 gold back to the building).
 3. The new stock must add up to the current stock: the form's "Rest"
    must be 0 before it can be sent (17_3.tpl:152-162, testSum) and the
    server refuses a sum above the stock (Market.php:352). This port
    requires equality, as the form did.
 4. No resource can exceed the storage: the form caps wood, clay and iron
    at the warehouse and crop at the granary (17_3.tpl:68-69, max123 and
    max4).
 5. A village holding a Wonder of the World cannot trade (Market.php:349,
    f99t != 40; 17_3.tpl:172).
 6. Village ownership; no negative amounts.

# Stream and events

The command lives on the village's stream: the stock is the village's.
Gold is side-loaded from the gold_balance read model and the GoldSpent
(AggregateID = PlayerID) is appended here, as finish_construction does.

NPCTradeCompleted records the trade (old and new stock, the tick). The
balance change itself is emitted as ResourcesConsumed (the old stock) and
ResourcesReceived (the new stock) with the same Tick, so every village
state and read model that already evolves those (queue_building,
hold_celebration, send_resources, village_overview, economy.Village)
sees the new stock without learning a new event. Once the economy settles
production on access the pair can be applied the same way: settle up to
Tick, take the old out, put the new in.
*/
package npc_trade
