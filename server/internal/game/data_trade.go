package game

// TradeBalance is the world-invariant tuning of player to player trades: how long an offer waits, how many
// public posts a player may have out, and how long a post may take to deliver.

var TradeBalance = struct {
	// OfferExpiryMs is the fallback offer duration for worlds stored before the world setting existed: 24 real hours.
	OfferExpiryMs int64 `json:"offerExpiryMs"`
	// PublicPerVillage is how many *distinct* public posts one village may have out at once. The cap is per origin
	// village, because it is that village's merchants that deliver; copies of a post already on the board are free.
	PublicPerVillage int `json:"publicPerVillage"`
	// MinDeliveryMs and MaxDeliveryMs bound how long a post may take to reach the taker, measured as merchant
	// travel time. 0 means unlimited.
	MinDeliveryMs int64 `json:"minDeliveryMs"`
	MaxDeliveryMs int64 `json:"maxDeliveryMs"`
	// MerchantCurveAt is the market level at which merchants stop being one per level and start growing
	// quadratically: `(L - MerchantCurveAt + 1)^2 + MerchantCurveAt - 1`. Up to this level a market gives one
	// merchant per level; past it the top levels are worth their exponential build cost.
	MerchantCurveAt int `json:"merchantCurveAt"`
	// MinRatio and MaxRatio bound what a post wants per unit it gives. They keep the board a trade rather than a
	// hiding place for resources or a way to hand them to another account.
	MinRatio float64 `json:"minRatio"`
	MaxRatio float64 `json:"maxRatio"`
	// WithdrawDelayMs is how long a fresh offer must stay up before its poster may take it back, so the market
	// cannot be used as a store that empties the moment a raid appears.
	WithdrawDelayMs int64 `json:"withdrawDelayMs"`
}{
	OfferExpiryMs:    24 * MsPerHour,
	PublicPerVillage: 6,
	MinDeliveryMs:    MsPerHour,
	MaxDeliveryMs:    24 * MsPerHour,
	MerchantCurveAt:  11,
	MinRatio:         0.5,
	MaxRatio:         2,
	WithdrawDelayMs:  10 * MsPerMinute,
}
