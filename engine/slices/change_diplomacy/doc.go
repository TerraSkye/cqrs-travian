/*
Package change_diplomacy handles the diplomacy between alliances:
confederations, non-aggression pacts and war.

# Business Rules (ported from Alliance::changediplomacy, GameEngine/Alliance.php:578-618,
allianz.php:250-283, Templates/Alliance/chgdiplo.tpl and the diplomacy
functions of GameEngine/Database.php:3305-3463)

OfferCommand:

 1. The player needs the diplomacy permission, opt6 (Alliance.php:581,
    NO_PERMISSION; allianz.php:251).
 2. A tag and a kind are required (Alliance.php:582, 614,
    NAME_OR_DIPL_EMPTY); the kind is 1 confederation, 2 non-aggression
    pact or 3 war (chgdiplo.tpl:47-55; Alliance.php:588, 608,
    WRONG_DIPLOMACY).
 3. The tag must be an alliance of the world (Alliance.php:585, 612,
    ALLY_DOESNT_EXISTS; Database::getAllianceID looks up by tag) and not
    the own one (Alliance.php:587, 610, CANNOT_INVITE_SAME_ALLY).
 4. No row may exist between the two alliances yet, in either direction
    and whether accepted or not (Alliance.php:589, 606,
    Database::diplomacyInviteCheck2, Database.php:3361-3367); the page
    side-loads AlreadyRelated from the alliances read model, and the
    aggregate also checks the rows it knows.
 5. Limits (Alliance.php:590, 604, Database::diplomacyCheckLimits,
    Database.php:3455-3463): war is unlimited; of confederations and of
    pacts an alliance may be the proposer of fewer than three rows and
    the target of fewer than three, pending or accepted. OffersMade and
    OffersReceived are side-loaded.
 6. The row starts unaccepted (Database::diplomacyInviteAdd,
    Database.php:3305-3310); both alliances get a news line
    (Alliance.php:592-600).

RespondCommand (allianz.php:269-278):

 7. The target alliance's player with opt6 accepts (accepted = 1,
    Database::diplomacyInviteAccept, Database.php:3337-3342) or denies
    (row deleted, diplomacyInviteDenied, Database.php:3344-3349) an
    offer made to it. The offer is a fact on the proposer's stream, so
    ProposerAllianceID and Type are side-loaded from the read model;
    an offer already answered on this stream is refused.

CancelCommand (allianz.php:264-267, 279-282):

 8. The proposer withdraws its own pending offer
    (Database::diplomacyCancelOffer, Database.php:3330-3335).
 9. Either side ends an accepted relationship
    (Database::diplomacyCancelExistingRelationship, Database.php:3447-3452).

# Streams

One stream per alliance. Each step is recorded on the stream of the
alliance that acted, with DiplomacyID naming the row across both: the
offer on the proposer's, the answer on the target's, a cancellation on
the actor's. The alliances read model folds every stream and shows own
offers, foreign offers and existing relationships for both sides, as
chgdiplo.tpl did from the single diplomacy table.

Output: AllianceDiplomacyChanged with Status offered, accepted, declined,
cancelled or ended.
*/
package change_diplomacy
