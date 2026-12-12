/*
Package accept_trade_offer closes a Marketplace offer for another village
and sends both sides' merchants on their way.

# Where the command lives

The offer is state of the offering village (its stream holds
TradeOfferCreated), so Command runs on the offering village's stream:
that is the only place that knows whether the offer is still open, which
rules out two villages accepting the same offer. The acceptor's side of
the check (stock, free merchants and their capacity, tribe, alliance) is
side-loaded by the page from the acceptor's village read model, like the
distance; the acceptor's stream cannot be read here (one stream per
aggregate, EVENTMODELING.md).

What the acceptor owes cannot be written to the offering village's stream
either: the acceptor's stock and its merchants on a trip live on its own
stream. So Command records the acceptance (TradeOfferAccepted, with the
payment's trade id, amount, merchants and arrival) and dispatches the
offerer's merchants (MerchantsSent on the offering village's stream), and
the trade_payments_due todo list with the trade_payment processor sends
PayCommand to the acceptor's stream, which emits the acceptor's
MerchantsSent and ResourcesConsumed. PayCommand does not check the stock
again: the acceptance is a fact and the original debited both sides in one
go (Market.php:261-283); it is idempotent by trade id.

# Business Rules (ported from Market::acceptOffer, Market.php:229-291)

 1. The offer exists and is open (getMarketInfo, Market.php:232; accepted
    offers are removed at 285).
 2. The acceptor's merchants needed: one when the wanted amount fits one
    merchant's capacity, else round up amount / capacity, at the
    acceptor's capacity (Market.php:233-240).
 3. The acceptor's stock covers the wanted amount (Market.php:243, "e1").
    The list shows "Not enough resources" already at equal stock
    (17_1.tpl:105 uses <=); the guard follows acceptOffer's >.
 4. Not the acceptor's own village (Market.php:248, "e2"): the original
    compared villages, not players, so a player's other villages may
    accept (getMarket mode 1 lists them, Database.php:5636).
 5. An alliance-only offer needs the acceptor's alliance to match
    (Market.php:249, "e2"); the alliance is side-loaded, Nil without one.
 6. The offer's maximum transport time, when set, must cover the
    acceptor's merchants' travel to the offerer (Market.php:250, "e2";
    loadOnsale hides such offers, Market.php:304). The original stored
    "maxtime" in seconds (addOffer, Market.php:204) and multiplied it by
    3600 again in both comparisons, so the limit never bit; this port
    compares hours * 3600 with the travel in ticks (one tick per real
    second, support.SecondsPerTick), which is the evident intent and what
    the form promises ("max. time of transport: N hours").
 7. The acceptor has the merchants (Market.php:256, "e3").
 8. Two merchant trips start at once (Market.php:261-279): the acceptor's
    merchants carry the wanted amount to the offerer at the acceptor's
    tribe's speed, the offerer's merchants (as many as the offer holds)
    carry the offered amount to the acceptor at the offerer's tribe's
    speed (procDistanceTime, Generator.php:34-61).
 9. The acceptor's resources leave its village (Market.php:281-283); the
    offerer's left at creation.

Both trips complete like any other: merchants_en_route schedules the
delivery (send_resources.DeliverCommand on the receiving village) and the
return (send_resources.ReturnCommand on the sending village), whose
shapes fit as they are.
*/
package accept_trade_offer
