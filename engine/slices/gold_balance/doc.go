// Package gold_balance keeps each player's gold as the original kept the
// users table's gold column: what was purchased (GoldPurchased) minus what
// was spent (GoldSpent), with the statement a2b2.php showed. It reads both
// events from the global log whichever stream they were appended on, so a
// spend recorded on a village's stream (finishing constructions, the NPC
// merchant) counts as much as one on the player's (Plus activations).
//
// Commands that spend gold side-load the balance from this read model
// (their stream cannot know the spends on other streams); the Plus screen
// shows it.
package gold_balance
