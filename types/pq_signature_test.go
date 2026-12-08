package types

import (
	"encoding/json"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pqTransactionJSON = `{
	"gas":"0x5208",
	"input":"0x",
	"nonce":"0x1",
	"r":"0x0",
	"s":"0x0",
	"v":"0x0",
	"value":"0x1",
	"pqSignature":{"scheme":"0x1","publicKey":"0x0102","signature":"0x0304"}
}`

func TestPqSignatureJSON(t *testing.T) {
	cases := []struct {
		hex    string
		scheme uint64
	}{
		{"0x1", PqSchemeMLDSA44},
		{"0x2", PqSchemeFNDSA512},
		{"0x3", PqSchemeSLHDSASha2128s},
		{"0x4", PqSchemeLMS},
	}
	for _, tc := range cases {
		input := `{"scheme":"` + tc.hex + `","publicKey":"0x0102","signature":"0x0304"}`
		var sig PqSignature
		require.NoError(t, json.Unmarshal([]byte(input), &sig))
		assert.Equal(t, tc.scheme, sig.Scheme)
		assert.Equal(t, []byte{0x01, 0x02}, sig.PublicKey)
		assert.Equal(t, []byte{0x03, 0x04}, sig.Signature)

		encoded, err := json.Marshal(sig)
		require.NoError(t, err)
		assert.JSONEq(t, input, string(encoded))
	}
}

func TestTransactionDetailPqSignatureJSON(t *testing.T) {
	var tx TransactionDetail
	require.NoError(t, json.Unmarshal([]byte(pqTransactionJSON), &tx))
	require.NotNil(t, tx.PqSignature)
	assert.Equal(t, PqSchemeMLDSA44, tx.PqSignature.Scheme)
	assert.Equal(t, []byte{0x01, 0x02}, tx.PqSignature.PublicKey)
	assert.Equal(t, []byte{0x03, 0x04}, tx.PqSignature.Signature)
	require.NotNil(t, tx.V)
	require.NotNil(t, tx.R)
	require.NotNil(t, tx.S)
	assert.Zero(t, tx.V.Sign())
	assert.Zero(t, tx.R.Sign())
	assert.Zero(t, tx.S.Sign())

	encoded, err := json.Marshal(tx)
	require.NoError(t, err)
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &raw))
	assert.JSONEq(t, `{"scheme":"0x1","publicKey":"0x0102","signature":"0x0304"}`, string(raw["pqSignature"]))

	_, err = tx.ToEthTransaction()
	require.EqualError(t, err, "post-quantum transactions cannot be converted to go-ethereum transactions")
}

func TestTransactionDetailWithoutPqSignature(t *testing.T) {
	input := `{"gas":"0x5208","input":"0x","nonce":"0x1","r":"0x1","s":"0x2","v":"0x1b","value":"0x0"}`
	var tx TransactionDetail
	require.NoError(t, json.Unmarshal([]byte(input), &tx))
	assert.Nil(t, tx.PqSignature)

	encoded, err := json.Marshal(tx)
	require.NoError(t, err)
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &raw))
	_, ok := raw["pqSignature"]
	assert.False(t, ok)
}

func TestAccountPendingTransactionsPqSignature(t *testing.T) {
	input := `{"pendingTransactions":[` + pqTransactionJSON + `],"pendingCount":"0x1"}`
	var pending AccountPendingTransactions
	require.NoError(t, json.Unmarshal([]byte(input), &pending))
	require.Len(t, pending.PendingTransactions, 1)
	require.NotNil(t, pending.PendingTransactions[0].PqSignature)
	assert.Equal(t, PqSchemeMLDSA44, pending.PendingTransactions[0].PqSignature.Scheme)
	assert.Equal(t, uint64(1), pending.PendingCount)
}

func TestTxpoolContentPqSignature(t *testing.T) {
	input := `{"pending":{"0x1111111111111111111111111111111111111111":{"1":` + pqTransactionJSON + `}},"queued":{}}`
	var content TxpoolContent
	require.NoError(t, json.Unmarshal([]byte(input), &content))

	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	tx, ok := content.Pending[addr]["1"]
	require.True(t, ok)
	require.NotNil(t, tx.PqSignature)
	assert.Equal(t, []byte{0x01, 0x02}, tx.PqSignature.PublicKey)
	assert.Equal(t, []byte{0x03, 0x04}, tx.PqSignature.Signature)
	assert.Empty(t, content.Queued)

	var from TxpoolContentFrom
	fromInput := `{"pending":{"1":` + pqTransactionJSON + `},"queued":{}}`
	require.NoError(t, json.Unmarshal([]byte(fromInput), &from))
	require.NotNil(t, from.Pending["1"].PqSignature)
	assert.Equal(t, PqSchemeMLDSA44, from.Pending["1"].PqSignature.Scheme)
}
