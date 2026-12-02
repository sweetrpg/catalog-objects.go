package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestReviewClaimRoundTripsOnLifecycleAndVolumeVersion(t *testing.T) {
	claim := &ReviewClaim{By: "rev", Token: "tok", At: time.UnixMilli(1700000000000).UTC()}

	lc, err := bson.Marshal(VersionLifecycle{Claim: claim})
	if err != nil {
		t.Fatal(err)
	}
	var gotLC VersionLifecycle
	if err := bson.Unmarshal(lc, &gotLC); err != nil {
		t.Fatal(err)
	}
	if gotLC.Claim == nil || gotLC.Claim.By != "rev" || gotLC.Claim.Token != "tok" || !gotLC.Claim.At.Equal(claim.At) {
		t.Fatalf("lifecycle claim lost: %+v", gotLC.Claim)
	}

	vv, err := bson.Marshal(VolumeVersion{Claim: claim})
	if err != nil {
		t.Fatal(err)
	}
	var gotVV VolumeVersion
	if err := bson.Unmarshal(vv, &gotVV); err != nil {
		t.Fatal(err)
	}
	if gotVV.Claim == nil || gotVV.Claim.Token != "tok" {
		t.Fatalf("volume claim lost: %+v", gotVV.Claim)
	}
}

func TestUnclaimedVersionStoresNoClaimField(t *testing.T) {
	raw, err := bson.Marshal(VersionLifecycle{})
	if err != nil {
		t.Fatal(err)
	}
	var doc bson.M
	if err := bson.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["claim"]; ok {
		t.Fatal("an unclaimed version must have no claim field, so {claim: absent} matches it")
	}
}
