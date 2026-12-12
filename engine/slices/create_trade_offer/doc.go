/*
Package create_trade_offer puts an offer on the Marketplace and takes it
off again, on the offering village's stream.

# Business Rules (ported from GameEngine/Market.php)

Creating (Market::addOffer, Market.php:140-213; the form is
Templates/Build/17_2.tpl:8-65):

 1. Village ownership; a Marketplace at level 1 or higher (loadMarket,
    Market.php:69: without one the village has no merchants, so
    addOffer's merchant check at line 200 fails).
 2. The offered and the wanted resource differ (Market.php:145-150, "e2").
 3. Both amounts are above zero (Market.php:151-156, "e2").
 4. Neither side is more than twice the other: m1 <= 2*m2 and m2 <= 2*m1
    (Market.php:157-168, "e2"), MaxRatio.
 5. The resource types are 1-4 (Market.php:169-174); here indexes 0-3.
 6. The stock covers the offered amount (Market.php:189, "e1").
 7. Merchants needed: one when the amount fits one merchant's capacity,
    else round up amount / capacity (Market.php:191-199); the capacity
    is the tribe's raised by the Trade Office (loadMarket, Market.php:
    73-78, support.MerchantCapacity). There must be a merchant available
    and enough of them (Market.php:200, "e3"). Available = the
    Marketplace's merchants less those on a trip and those held by open
    offers (Database::totalMerchantUsed, Database.php:5670-5686: open
    market rows count their merchants).
 8. The offered resources leave the village on creation (modifyResource
    mode 0, Market.php:202): ResourcesConsumed with the command's tick.
 9. The maximum transport time is the hours in the form when its
    checkbox is set, else 0 for no limit (Market.php:204-205; stored in
    seconds as "maxtime", shown as hours in 17_2.tpl:113).
 10. "Own alliance only" records the offerer's alliance when the box is
    checked, else 0 (Market.php:206); the box only shows when the player
    is in an alliance (17_2.tpl:39-42). The alliance is side-loaded
    (alliances land in parallel); without one the restriction is dropped
    as the original stored alliance 0.
 11. No expiry: nothing in the original removes an offer by time
    ("maxtime" only filters who may accept, Market.php:250 and 304), so
    TradeOfferExpired is not emitted.

Cancelling (Market::procRemove with t=2, a=5, del=<id>, Market.php:37-54;
the delete icon in 17_2.tpl:74):

 1. Only the village's own offer is found (getMarketField and addMarket
    mode 1 match id AND vref, Database.php:5576-5590 and 5609-5625).
 2. The offered amount comes back (getResourcesBack, Database.php:
    5548-5571): ResourcesReceived with the command's tick.
 3. The offer's merchants are free again once the row is gone (they were
    counted by totalMerchantUsed only while it was open).

The trade_offers read model lists the offers; accept_trade_offer closes
them.
*/
package create_trade_offer
