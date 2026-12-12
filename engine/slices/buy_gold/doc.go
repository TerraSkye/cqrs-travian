/*
Package buy_gold credits gold to a player.

# Business Rules (ported from a2b2.php and Templates/Plus/1.tpl)

 1. The shop sells packages A-E of 60, 120, 360, 1000 and 2000 gold
    (1.tpl:63, 91, 120, 149, 178); a2b2.php credits the package's gold to
    the users table (a2b2.php:76-77 for package A).
 2. The payment itself happens outside the game. Here the command carries
    the verified purchase side-loaded (TransactionID, Amount, Package), as
    EVENTMODELING.md's payment adapter prescribes; in this port the Plus
    screen's "buy" link credits the package at once, debug style. The real
    shop is out of scope.
 3. A transaction is credited once: the same TransactionID again emits
    nothing.

The command lives on the player's stream (the first purchase creates it);
GoldPurchased feeds the gold_balance read model.
*/
package buy_gold
