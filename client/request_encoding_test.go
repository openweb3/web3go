package client

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	rpc "github.com/openweb3/go-rpc-provider"
	"github.com/openweb3/web3go/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// paramsCaptureProvider records the JSON encoding of outgoing request params.
type paramsCaptureProvider struct {
	method string
	params []json.RawMessage
	result string
}

func (p *paramsCaptureProvider) CallContext(_ context.Context, result interface{}, method string, args ...interface{}) error {
	p.method = method
	p.params = nil
	for _, arg := range args {
		b, err := json.Marshal(arg)
		if err != nil {
			return err
		}
		p.params = append(p.params, b)
	}
	return json.Unmarshal([]byte(p.result), result)
}

func (*paramsCaptureProvider) BatchCallContext(context.Context, []rpc.BatchElem) error {
	return errors.New("not implemented")
}

func (*paramsCaptureProvider) Subscribe(context.Context, string, interface{}, ...interface{}) (*rpc.ClientSubscription, error) {
	return nil, errors.New("not implemented")
}

func (*paramsCaptureProvider) SubscribeWithReconn(context.Context, string, interface{}, ...interface{}) *rpc.ReconnClientSubscription {
	return nil
}

func (*paramsCaptureProvider) Close() {}

func TestAccountPendingTransactionsParamsEncoding(t *testing.T) {
	provider := &paramsCaptureProvider{result: `null`}
	c := NewRpcEthClient(provider)
	addr := common.HexToAddress("0xBeD38c825459994002257DFBB88371E243204B6c")

	limit := uint64(20)
	_, err := c.AccountPendingTransactions(addr, big.NewInt(255), &limit)
	require.NoError(t, err)
	assert.Equal(t, "eth_getAccountPendingTransactions", provider.method)
	require.Len(t, provider.params, 3)
	assert.JSONEq(t, `"0xbed38c825459994002257dfbb88371e243204b6c"`, string(provider.params[0]))
	assert.JSONEq(t, `"0xff"`, string(provider.params[1]))
	assert.JSONEq(t, `"0x14"`, string(provider.params[2]))

	_, err = c.AccountPendingTransactions(addr, nil, nil)
	require.NoError(t, err)
	require.Len(t, provider.params, 3)
	assert.JSONEq(t, `null`, string(provider.params[1]))
	assert.JSONEq(t, `null`, string(provider.params[2]))
}

func TestBlockOverridesParamsEncoding(t *testing.T) {
	gasLimit := hexutil.Uint64(30_000_000)
	recipient := common.HexToAddress("0x0000000000000000000000000000000000000001")
	blockOverrides := &types.BlockOverrides{
		Number:        (*hexutil.Big)(big.NewInt(100)),
		GasLimit:      &gasLimit,
		FeeRecipient:  &recipient,
		BaseFeePerGas: (*hexutil.Big)(big.NewInt(7)),
	}
	expected := `{"number":"0x64","gasLimit":"0x1c9c380","feeRecipient":"0x0000000000000000000000000000000000000001","baseFeePerGas":"0x7"}`

	provider := &paramsCaptureProvider{result: `"0x"`}
	c := NewRpcEthClient(provider)
	_, err := c.Call(types.CallRequest{}, nil, nil, blockOverrides)
	require.NoError(t, err)
	assert.Equal(t, "eth_call", provider.method)
	require.Len(t, provider.params, 4)
	assert.JSONEq(t, expected, string(provider.params[3]))

	provider.result = `"0x5208"`
	_, err = c.EstimateGas(types.CallRequest{}, nil, nil, blockOverrides)
	require.NoError(t, err)
	assert.Equal(t, "eth_estimateGas", provider.method)
	require.Len(t, provider.params, 4)
	assert.JSONEq(t, expected, string(provider.params[3]))

	// Round trip with the canonical camelCase keys.
	var decoded types.BlockOverrides
	require.NoError(t, json.Unmarshal([]byte(expected), &decoded))
	assert.Equal(t, *blockOverrides, decoded)
}

func TestBlockOverridesJSONOmitsUnsetFields(t *testing.T) {
	gasLimit := hexutil.Uint64(0x10000)
	b, err := json.Marshal(&types.BlockOverrides{GasLimit: &gasLimit})
	require.NoError(t, err)
	assert.JSONEq(t, `{"gasLimit":"0x10000"}`, string(b))

	b, err = json.Marshal(&types.BlockOverrides{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(b))
}
