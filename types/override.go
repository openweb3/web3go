package types

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

// OverrideAccount indicates the overriding fields of account during the execution
// of a message call.
// Note, state and stateDiff can't be specified at the same time. If state is
// set, message execution will only use the data in the given state. Otherwise
// if stateDiff is set, all diff will be applied first and then execute the call
// message.
type OverrideAccount struct {
	Nonce            *hexutil.Uint64             `json:"nonce"`
	Code             *hexutil.Bytes              `json:"code"`
	Balance          *hexutil.Big                `json:"balance"`
	State            map[common.Hash]common.Hash `json:"state"`
	StateDiff        map[common.Hash]common.Hash `json:"stateDiff"`
	MovePrecompileTo *common.Address             `json:"movePrecompileToAddress"`
}

// StateOverride is the collection of overridden accounts.
type StateOverride map[common.Address]OverrideAccount

// BlockOverrides is a set of header fields to override.
type BlockOverrides struct {
	Number        *hexutil.Big       `json:"number,omitempty"`
	Difficulty    *hexutil.Big       `json:"difficulty,omitempty"` // No-op if we're simulating post-merge calls.
	Time          *hexutil.Uint64    `json:"time,omitempty"`
	GasLimit      *hexutil.Uint64    `json:"gasLimit,omitempty"`
	FeeRecipient  *common.Address    `json:"feeRecipient,omitempty"`
	PrevRandao    *common.Hash       `json:"prevRandao,omitempty"`
	BaseFeePerGas *hexutil.Big       `json:"baseFeePerGas,omitempty"`
	BlobBaseFee   *hexutil.Big       `json:"blobBaseFee,omitempty"`
	BeaconRoot    *common.Hash       `json:"beaconRoot,omitempty"`
	Withdrawals   *types.Withdrawals `json:"withdrawals,omitempty"`
}
