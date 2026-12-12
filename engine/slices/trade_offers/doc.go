/*
Package trade_offers keeps the open offers of every world's Marketplaces,
for the Marketplace's "Buy" tab (Templates/Build/17_1.tpl) and the "Own
offers" table of its "Offer" tab (17_2.tpl:67-123).

# What the read model holds (ported from GameEngine/Market.php)

An offer is one resource for another (market.gtype/gamt, wtype/wamt),
with the offerer's merchants held for it, its maximum transport time in
hours and whether it is for the offerer's alliance only
(Database::addMarket, Database.php:5609-5625). It is listed from
TradeOfferCreated until TradeOfferAccepted or TradeOfferCancelled; the
original had no expiry, so TradeOfferExpired is not handled.

The "Buy" list (Market::loadOnsale, Market.php:295-310, via
Database::getMarket mode 1, Database.php:5627-5641) is computed per
viewer by Query: other villages' offers (vref != the viewer's village),
public ones or those of the viewer's alliance, whose maximum time covers
the viewer's merchants' travel to the offerer (duration <= maxtime or
maxtime == 0; the viewer's tribe gives the speed, procDistanceTime at
Generator.php:34-61), sorted by that travel time ascending (multisort at
Market.php:309). The distance comes from the offerer's village coordinate
kept here and the viewer's coordinate side-loaded in the query; the world
size and speed are kept from WorldCreated. Each listing carries the
columns of 17_1.tpl:64-116: offered, wanted, player (linked to the
village on the map, 17_1.tpl:102-103), duration, and whether the viewer
can accept it: "Not enough resources" when its stock is short
(17_1.tpl:105), "Not Enough Merchant" when it lacks the merchants to carry
the wanted amount (17_1.tpl:80-86 and 108), else the accept link.

The "Own offers" table (17_2.tpl:67-123, Database::getMarket mode 0) is
OwnQuery: the village's open offers with the offered amount, the ratio
wanted/offered (17_2.tpl:90-91), the wanted amount, merchants, alliance
yes/no and the maximum time in hours or "All" (17_2.tpl:111-119), plus
the merchants the open offers hold, which the Marketplace page subtracts
from the free merchants (Database::totalMerchantUsed).

Not ported: the 40-per-page paging of the list (17_1.tpl:77 and 124-145)
and the Plus-only filters by resource and ratio (17_1.tpl:18-48,
Market::filterNeed).
*/
package trade_offers
