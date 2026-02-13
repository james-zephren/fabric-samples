
package main 


// ---- Land Parcel ----
type LandParcel struct {
	ParcelID    string `json:"parcel_id"`
	OwnerID     string `json:"owner_id"`
	TitleHash   string `json:"title_hash"`
	Status      string `json:"status"`
	RegisteredBy string `json:"registered_by"`
	CreatedAt   string `json:"created_at"`
}

// ---- Transfer Request ----
type TransferRequest struct {
	TransferID string `json:"transfer_id"`
	ParcelID   string `json:"parcel_id"`
	FromOwner  string `json:"from_owner"`
	ToOwner    string `json:"to_owner"`
	Status     string `json:"status"`
	Timestamp  string `json:"timestamp"`
}
