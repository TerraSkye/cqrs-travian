// Package plus_features keeps, per player, until which tick each Plus
// menu feature runs: the Plus account and the four +25% production
// bonuses (the users table's plus, b1-b4). The Plus screen shows the
// remaining time and "Activate" or "Extend"; the economy's production
// will read ProductionBonus() for the bonuses (see
// gold_balance/INTEGRATION.md). Expiry is a comparison with the world's
// tick, not an event.
package plus_features
