/*
Package send_resources sends resources with merchants from the Marketplace
to another village, and completes the trip.

# Business Rules (ported from Market::sendResource and Automation::marketComplete)

 1. Village ownership; a Marketplace at level 1 or higher.
 2. Not to the village itself; something must be sent, and no more than the
    stock holds.
 3. Each merchant carries MerchantCapacity (tribe, Trade Office); the trip
    needs ceil(total / capacity) merchants, and only the Marketplace's
    merchants that are not out may go (Merchants(level) minus those away).
 4. Merchants travel at the tribe's speed (16/12/24 fields per hour); the
    distance is side-loaded by the page, which knows the world.
 5. On arrival (DeliverCommand on the target's stream) the target receives
    the resources; the merchants then travel back and are free again on
    return (ReturnCommand on the source's stream).

The merchants_en_route todo list and the merchant_movement processor drive
the arrival and the return.
*/
package send_resources
