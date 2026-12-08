package types

import (
	"encoding/json"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	ethtypes "github.com/ethereum/go-ethereum/core/types"

	rpc "github.com/openweb3/go-rpc-provider"
	"github.com/pkg/errors"
)

//go:generate gencodec -type BlockProperties -field-override blockPropertiesMarshaling -out gen_block_properties_json.go
type BlockProperties struct {
	TxHash         *common.Hash   `json:"txHash,omitempty"`
	InnerBlockHash common.Hash    `json:"innerBlockHash"`
	Coinbase       common.Address `json:"coinbase"`
	Difficulty     *big.Int       `json:"difficulty"`
	GasLimit       *big.Int       `json:"gasLimit"`
	Timestamp      uint64         `json:"timestamp"`
	BaseFeePerGas  *big.Int       `json:"baseFeePerGas,omitempty"`
}

type blockPropertiesMarshaling struct {
	Difficulty    *hexutil.Big   `json:"difficulty"`
	GasLimit      *hexutil.Big   `json:"gasLimit"`
	Timestamp     hexutil.Uint64 `json:"timestamp"`
	BaseFeePerGas *hexutil.Big   `json:"baseFeePerGas,omitempty"`
}

// CreateAccessListResult is returned by eth_createAccessList.
//
//go:generate gencodec -type CreateAccessListResult -field-override createAccessListResultMarshaling -out gen_create_access_list_result_json.go
type CreateAccessListResult struct {
	AccessList ethtypes.AccessList `json:"accessList"`
	GasUsed    *big.Int            `json:"gasUsed"`
	Error      *string             `json:"error,omitempty"`
}

type createAccessListResultMarshaling struct {
	GasUsed *hexutil.Big `json:"gasUsed"`
}

//go:generate gencodec -type Block -field-override blockMarshaling -out gen_block_json.go
type Block struct {
	Author          *common.Address      `json:"author,omitempty"`
	BaseFeePerGas   *big.Int             `json:"baseFeePerGas,omitempty"`
	Difficulty      *big.Int             `json:"difficulty"     gencodec:"required"`
	ExtraData       []byte               `json:"extraData"`
	GasLimit        uint64               `json:"gasLimit"`
	EspaceGasLimit  uint64               `json:"espaceGasLimit,omitempty"` // only support for conflux network
	GasUsed         uint64               `json:"gasUsed"`
	Hash            common.Hash          `json:"hash"`
	LogsBloom       ethtypes.Bloom       `json:"logsBloom"`
	Miner           common.Address       `json:"miner"`
	MixHash         *common.Hash         `json:"mixHash,omitempty"` //+ *v return from geth node but not parity
	Nonce           *ethtypes.BlockNonce `json:"nonce,omitempty"`   //+ *v return from geth node but not parity
	Number          *big.Int             `json:"number"         gencodec:"required"`
	ParentHash      common.Hash          `json:"parentHash"`
	ReceiptsRoot    common.Hash          `json:"receiptsRoot"`
	Size            uint64               `json:"size"`
	StateRoot       common.Hash          `json:"stateRoot"`
	Timestamp       uint64               `json:"timestamp"`
	TotalDifficulty *big.Int             `json:"totalDifficulty,omitempty"` //un-include in GetUncleByBlockHashAndIndex and GetUncleByBlockNumberAndIndex

	// Transactions type is []common.Hash when fullTx is false, otherwise []Transaction
	Transactions     TxOrHashList  `json:"transactions"`
	TransactionsRoot common.Hash   `json:"transactionsRoot"`
	Uncles           []common.Hash `json:"uncles"`
	Sha3Uncles       common.Hash   `json:"sha3Uncles"`
	// SealFields       [][]byte         `json:"sealFields"` //+ ?

	Withdrawals           []ethtypes.Withdrawal `json:"withdrawals,omitempty"`
	WithdrawalsRoot       *common.Hash          `json:"withdrawalsRoot,omitempty"`
	BlobGasUsed           uint64                `json:"blobGasUsed,omitempty"`
	ExcessBlobGas         uint64                `json:"excessBlobGas,omitempty"`
	ParentBeaconBlockRoot *common.Hash          `json:"parentBeaconBlockRoot,omitempty"`
}

func (b *Block) Header() (*Header, error) {

	if b.MixHash == nil {
		return nil, errors.New("MixHash is nil")
	}

	if b.Nonce == nil {
		return nil, errors.New("Nonce is nil")
	}

	h := Header{
		HeaderExtra: HeaderExtra{
			Author: b.Author,
			Hash:   &b.Hash,
		},

		Header: ethtypes.Header{
			ParentHash:  b.ParentHash,
			UncleHash:   b.Sha3Uncles,
			Coinbase:    b.Miner,
			Root:        b.StateRoot,
			TxHash:      b.TransactionsRoot,
			ReceiptHash: b.ReceiptsRoot,
			Bloom:       b.LogsBloom,
			Difficulty:  b.Difficulty,
			Number:      b.Number,
			GasLimit:    b.GasLimit,
			GasUsed:     b.GasUsed,
			Time:        b.Timestamp,
			Extra:       b.ExtraData,
			MixDigest:   *b.MixHash,
			Nonce:       *b.Nonce,
			BaseFee:     b.BaseFeePerGas,
		},
	}
	return &h, nil
}

type blockMarshaling struct {
	Author          *common.Address      `json:"author,omitempty"`
	BaseFeePerGas   *hexutil.Big         `json:"baseFeePerGas,omitempty"`
	Difficulty      *hexutil.Big         `json:"difficulty"`
	ExtraData       hexutil.Bytes        `json:"extraData"`
	GasLimit        hexutil.Uint64       `json:"gasLimit"`
	EspaceGasLimit  hexutil.Uint64       `json:"espaceGasLimit,omitempty"` // only support for conflux network
	GasUsed         hexutil.Uint64       `json:"gasUsed"`
	Hash            common.Hash          `json:"hash"`
	LogsBloom       ethtypes.Bloom       `json:"logsBloom"`
	Miner           common.Address       `json:"miner"`
	MixHash         *common.Hash         `json:"mixHash,omitempty"` //+ *v return from geth node but not parity
	Nonce           *ethtypes.BlockNonce `json:"nonce,omitempty"`   //+ *v return from geth node but not parity
	Number          *hexutil.Big         `json:"number"`
	ParentHash      common.Hash          `json:"parentHash"`
	ReceiptsRoot    common.Hash          `json:"receiptsRoot"`
	Size            hexutil.Uint64       `json:"size"`
	StateRoot       common.Hash          `json:"stateRoot"`
	Timestamp       hexutil.Uint64       `json:"timestamp"`
	TotalDifficulty *hexutil.Big         `json:"totalDifficulty,omitempty"` //un-include in GetUncleByBlockHashAndIndex and GetUncleByBlockNumberAndIndex

	// Transactions type is []common.Hash when fullTx is false, otherwise []Transaction
	Transactions     TxOrHashList  `json:"transactions"`
	TransactionsRoot common.Hash   `json:"transactionsRoot"`
	Uncles           []common.Hash `json:"uncles"`
	Sha3Uncles       common.Hash   `json:"sha3Uncles"`
	// SealFields       []hexutil.Bytes         `json:"sealFields"` //+ ?

	Withdrawals           []ethtypes.Withdrawal `json:"withdrawals,omitempty"`
	WithdrawalsRoot       *common.Hash          `json:"withdrawalsRoot,omitempty"`
	BlobGasUsed           hexutil.Uint64        `json:"blobGasUsed,omitempty"`
	ExcessBlobGas         hexutil.Uint64        `json:"excessBlobGas,omitempty"`
	ParentBeaconBlockRoot *common.Hash          `json:"parentBeaconBlockRoot,omitempty"`
}

// Post-quantum signature scheme ids returned by Conflux eSpace.
// See conflux-rust PqSignature: 1 ML-DSA-44, 2 FN-DSA-512, 3 SLH-DSA-SHA2-128s, 4 LMS.
const (
	PqSchemeMLDSA44        uint64 = 1
	PqSchemeFNDSA512       uint64 = 2
	PqSchemeSLHDSASha2128s uint64 = 3
	PqSchemeLMS            uint64 = 4
)

// PqSignature is the post-quantum signature of a 1559 or 7702 transaction.
// When it is set, the transaction's v, r and s are zero.
//
//go:generate gencodec -type PqSignature -field-override pqSignatureMarshaling -out gen_pq_signature_json.go
type PqSignature struct {
	Scheme    uint64 `json:"scheme"    gencodec:"required"`
	PublicKey []byte `json:"publicKey" gencodec:"required"`
	Signature []byte `json:"signature" gencodec:"required"`
}

type pqSignatureMarshaling struct {
	Scheme    hexutil.Uint64 `json:"scheme"`
	PublicKey hexutil.Bytes  `json:"publicKey"`
	Signature hexutil.Bytes  `json:"signature"`
}

// "testomit" tag is used to omit the field in rpc test, omit when testomit is true and un-omit when testomit is false.
//
//go:generate gencodec -type TransactionDetail -field-override plainTransactionMarshaling -out gen_plain_transaction_json.go
type TransactionDetail struct {
	Accesses          ethtypes.AccessList             `json:"accessList,omitempty"`
	AuthorizationList []ethtypes.SetCodeAuthorization `json:"authorizationList,omitempty"`
	BlockHash         *common.Hash                    `json:"blockHash"`
	BlockNumber       *big.Int                        `json:"blockNumber"`
	ChainID           *big.Int                        `json:"chainId,omitempty"`
	// Creates not guarantee to be valid, it's valid for parity node but not geth node
	Creates              *common.Address `json:"creates,omitempty"                                   testomit:"false"`
	From                 common.Address  `json:"from"`
	Gas                  uint64          `json:"gas"                            gencodec:"required"`
	GasPrice             *big.Int        `json:"gasPrice"`
	Hash                 common.Hash     `json:"hash"`
	Input                hexutil.Bytes   `json:"input"                          gencodec:"required"`
	MaxFeePerGas         *big.Int        `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas *big.Int        `json:"maxPriorityFeePerGas,omitempty"`
	Nonce                uint64          `json:"nonce"                          gencodec:"required"`
	// Creates not guarantee to be valid, it's valid for parity node but not geth node
	PublicKey *hexutil.Bytes `json:"publicKey,omitempty"                                 testomit:"false"` //+ x
	R         *big.Int       `json:"r"                              gencodec:"required"`
	// Creates not guarantee to be valid, it's valid for parity node but not geth node
	Raw       *hexutil.Bytes `json:"raw,omitempty"                                       testomit:"false"` //+ x
	S         *big.Int       `json:"s"                              gencodec:"required"`
	StandardV *big.Int       `json:"standardV,omitempty"`
	// Status not guarantee to be valid, it's valid for some evm compatible chains, such as conflux chain
	Status           *uint64         `json:"status,omitempty"`
	To               *common.Address `json:"to" rlp:"nil"`
	TransactionIndex *uint64         `json:"transactionIndex"`
	Type             *uint64         `json:"type,omitempty"`
	V                *big.Int        `json:"v"                              gencodec:"required"`
	Value            *big.Int        `json:"value"                          gencodec:"required"`
	YParity          *uint64         `json:"yParity,omitempty"`
	// PqSignature is set for a post-quantum signature. v, r and s are zero in that case.
	PqSignature *PqSignature `json:"pqSignature,omitempty"`
}

// ToEthTransaction converts the transaction detail using go-ethereum's JSON validation.
// Blob transactions (type 0x3) are not supported: TransactionDetail does not retain
// maxFeePerBlobGas or blobVersionedHashes from the RPC response, so conversion
// returns a go-ethereum validation error for the missing required fields.
// Post-quantum transactions are not supported: go-ethereum has no representation
// for pqSignature, and v, r and s are zero for those transactions.
func (t *TransactionDetail) ToEthTransaction() (*ethtypes.Transaction, error) {
	if t.PqSignature != nil {
		return nil, errors.New("post-quantum transactions cannot be converted to go-ethereum transactions")
	}

	data, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}

	var tx ethtypes.Transaction
	if err := tx.UnmarshalJSON(data); err != nil {
		return nil, err
	}

	return &tx, nil
}

type plainTransactionMarshaling struct {
	Accesses             ethtypes.AccessList             `json:"accessList,omitempty"`
	AuthorizationList    []ethtypes.SetCodeAuthorization `json:"authorizationList,omitempty"`
	BlockHash            *common.Hash                    `json:"blockHash"`
	BlockNumber          *hexutil.Big                    `json:"blockNumber"`
	ChainID              *hexutil.Big                    `json:"chainId,omitempty"`
	Creates              *common.Address                 `json:"creates,omitempty"`
	From                 common.Address                  `json:"from"`
	Gas                  hexutil.Uint64                  `json:"gas"`
	GasPrice             *hexutil.Big                    `json:"gasPrice"`
	Hash                 common.Hash                     `json:"hash"`
	Input                hexutil.Bytes                   `json:"input"`
	MaxFeePerGas         *hexutil.Big                    `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas *hexutil.Big                    `json:"maxPriorityFeePerGas,omitempty"`
	Nonce                hexutil.Uint64                  `json:"nonce"`
	PublicKey            *hexutil.Bytes                  `json:"publicKey,omitempty"`
	R                    *hexutil.Big                    `json:"r"`
	Raw                  *hexutil.Bytes                  `json:"raw,omitempty"`
	S                    *hexutil.Big                    `json:"s"`
	StandardV            *hexutil.Big                    `json:"standardV,omitempty"`
	Status               *hexutil.Uint64                 `json:"status,omitempty"`
	To                   *common.Address                 `json:"to"`
	TransactionIndex     *hexutil.Uint64                 `json:"transactionIndex"`
	Type                 *hexutil.Uint64                 `json:"type"`
	V                    *hexutil.Big                    `json:"v"`
	Value                *hexutil.Big                    `json:"value"`
	YParity              *hexutil.Uint64                 `json:"yParity,omitempty"`
	PqSignature          *PqSignature                    `json:"pqSignature,omitempty"`
}

// "testomit" tag is used to omit the field in rpc test, omit when testomit is true and un-omit when testomit is false.
//
//go:generate gencodec -type Receipt -field-override receiptMarshaling -out gen_receipt_json.go
type Receipt struct {
	BlockHash   common.Hash `json:"blockHash"`
	BlockNumber uint64      `json:"blockNumber"`
	// Not guarantee to be valid, it's valid for some evm compatible chains, such as conflux chain
	BurntGasFee       *big.Int        `json:"burntGasFee,omitempty"`
	ContractAddress   *common.Address `json:"contractAddress"`
	CumulativeGasUsed uint64          `json:"cumulativeGasUsed"`
	EffectiveGasPrice *big.Int        `json:"effectiveGasPrice"`
	From              common.Address  `json:"from"`
	GasUsed           uint64          `json:"gasUsed"`
	GasFee            *big.Int        `json:"gasFee,omitempty"` // only support for conflux network
	Logs              []*Log          `json:"logs"`             //"logs"  [][]*ethtypes.Log // when receipt.Logs == nil
	LogsBloom         ethtypes.Bloom  `json:"logsBloom"`
	Root              []byte          `json:"root,omitempty"`   // when len(receipt.PostState) > 0
	Status            *uint64         `json:"status,omitempty"` // when len(receipt.PostState) = 0
	To                *common.Address `json:"to"`
	TransactionHash   common.Hash     `json:"transactionHash"`
	TransactionIndex  uint64          `json:"transactionIndex"`

	// Not guarantee to be valid, it's valid for some evm compatible chains, such as conflux chain
	TxExecErrorMsg *string `json:"txExecErrorMsg,omitempty"        testomit:"false"`
	Type           *uint64 `json:"type,omitempty"`
}
type receiptMarshaling struct {
	BlockHash         common.Hash     `json:"blockHash"`
	BlockNumber       hexutil.Uint64  `json:"blockNumber"`
	BurntGasFee       *hexutil.Big    `json:"burntGasFee,omitempty"`
	ContractAddress   *common.Address `json:"contractAddress"`
	CumulativeGasUsed hexutil.Uint64  `json:"cumulativeGasUsed"`
	EffectiveGasPrice *hexutil.Big    `json:"effectiveGasPrice"`
	From              common.Address  `json:"from"`
	GasUsed           hexutil.Uint64  `json:"gasUsed"`
	GasFee            *hexutil.Big    `json:"gasFee,omitempty"` // only support for conflux network
	Logs              []*Log          `json:"logs"`             //"logs"  [][]*ethtypes.Log // when receipt.Logs == nil
	LogsBloom         ethtypes.Bloom  `json:"logsBloom"`
	Root              hexutil.Bytes   `json:"root,omitempty"`   // when len(receipt.PostState) > 0
	Status            *hexutil.Uint64 `json:"status,omitempty"` // when len(receipt.PostState) = 0
	To                *common.Address `json:"to"`
	TransactionHash   common.Hash     `json:"transactionHash"`
	TransactionIndex  hexutil.Uint64  `json:"transactionIndex"`
	TxExecErrorMsg    *string         `json:"txExecErrorMsg"`
	Type              *hexutil.Uint64 `json:"type,omitempty"`
}

// CallRequest represents the arguments to construct a new transaction
// or a message call.
//
//go:generate gencodec -type CallRequest -field-override callRequestMarshaling -out gen_call_request_json.go
type CallRequest struct {
	From                 *common.Address `json:"from,omitempty"`
	To                   *common.Address `json:"to,omitempty"`
	Gas                  *uint64         `json:"gas,omitempty"`
	GasPrice             *big.Int        `json:"gasPrice,omitempty"`
	MaxFeePerGas         *big.Int        `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas *big.Int        `json:"maxPriorityFeePerGas,omitempty"`
	Value                *big.Int        `json:"value,omitempty"`
	Nonce                *uint64         `json:"nonce,omitempty"`

	Data  []byte `json:"data,omitempty"`
	Input []byte `json:"input,omitempty"`

	// Introduced by AccessListTxType transaction.
	AccessList        *ethtypes.AccessList            `json:"accessList,omitempty"`
	AuthorizationList []ethtypes.SetCodeAuthorization `json:"authorizationList,omitempty"`
	ChainID           *big.Int                        `json:"chainId,omitempty"` //+ *v throw if chainId is consensus
	Type              *uint64                         `json:"type,omitempty"`
}

type callRequestMarshaling struct {
	From                 *common.Address `json:"from,omitempty"`
	To                   *common.Address `json:"to,omitempty"`
	Gas                  *hexutil.Uint64 `json:"gas,omitempty"`
	GasPrice             *hexutil.Big    `json:"gasPrice,omitempty"`
	MaxFeePerGas         *hexutil.Big    `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas *hexutil.Big    `json:"maxPriorityFeePerGas,omitempty"`
	Value                *hexutil.Big    `json:"value,omitempty"`
	Nonce                *hexutil.Uint64 `json:"nonce,omitempty"`

	Data  hexutil.Bytes `json:"data,omitempty"`
	Input hexutil.Bytes `json:"input,omitempty"`

	// Introduced by AccessListTxType transaction.
	AccessList        *ethtypes.AccessList            `json:"accessList,omitempty"`
	AuthorizationList []ethtypes.SetCodeAuthorization `json:"authorizationList,omitempty"`
	ChainID           *hexutil.Big                    `json:"chainId,omitempty"` //+ *v throw if chainId is consensus
	Type              *hexutil.Uint64                 `json:"type,omitempty"`
}

//go:generate gencodec -type Log -field-override logMarshaling -out gen_log_json.go
type Log struct {
	Address             common.Address `json:"address"`
	BlockHash           common.Hash    `json:"blockHash"`
	BlockNumber         uint64         `json:"blockNumber"`
	BlockTimestamp      uint64         `json:"blockTimestamp"`
	Data                []byte         `json:"data"`
	Index               uint           `json:"logIndex"`
	LogType             *string        `json:"logType,omitempty"` //+ *v return by parity but not geth
	Removed             bool           `json:"removed"`
	Topics              []common.Hash  `json:"topics"`
	TxHash              common.Hash    `json:"transactionHash"`
	TxIndex             uint           `json:"transactionIndex"`
	TransactionLogIndex *uint          `json:"transactionLogIndex,omitempty"` //+ *v return by parity but not geth
}

func (l *Log) ToEthLog() *ethtypes.Log {
	return &ethtypes.Log{
		Address:     l.Address,
		Topics:      l.Topics,
		Data:        l.Data,
		BlockNumber: l.BlockNumber,
		TxHash:      l.TxHash,
		TxIndex:     l.TxIndex,
		BlockHash:   l.BlockHash,
		Index:       l.Index,
		Removed:     l.Removed,
	}
}

type logMarshaling struct {
	Address             common.Address `json:"address"`
	BlockHash           common.Hash    `json:"blockHash"`
	BlockNumber         hexutil.Uint64 `json:"blockNumber"`
	BlockTimestamp      hexutil.Uint64 `json:"blockTimestamp"`
	Data                hexutil.Bytes  `json:"data"`
	Index               hexutil.Uint   `json:"logIndex"`
	LogType             *string        `json:"logType,omitempty"` //+ *v return by parity but not geth
	Removed             bool           `json:"removed"`
	Topics              []common.Hash  `json:"topics"`
	TxHash              common.Hash    `json:"transactionHash"`
	TxIndex             hexutil.Uint   `json:"transactionIndex"`
	TransactionLogIndex *hexutil.Uint  `json:"transactionLogIndex,omitempty"` //+ *v return by parity but not geth
}

//go:generate gencodec -type FeeHistory -field-override feeHistoryMarshaling -out gen_fee_history_json.go
type FeeHistory struct {
	OldestBlock      *big.Int     `json:"oldestBlock"`             // block corresponding to first response value
	Reward           [][]*big.Int `json:"reward,omitempty"`        // list every txs priority fee per block
	BaseFee          []*big.Int   `json:"baseFeePerGas,omitempty"` // list of each block's base fee
	GasUsedRatio     []float64    `json:"gasUsedRatio"`            // ratio of gas used out of the total available limit
	BlobBaseFee      []*big.Int   `json:"baseFeePerBlobGas,omitempty"`
	BlobGasUsedRatio []float64    `json:"blobGasUsedRatio,omitempty"`
}

type blockRewardsMarshaling [][]*big.Int

func (r blockRewardsMarshaling) MarshalJSON() ([]byte, error) {
	var blocksRewards [][]*hexutil.Big
	for _, blockRewards := range r {
		var iBlockRewards []*hexutil.Big
		for _, item := range blockRewards {
			iBlockRewards = append(iBlockRewards, (*hexutil.Big)(item))
		}

		blocksRewards = append(blocksRewards, iBlockRewards)
	}

	return json.Marshal(blocksRewards)
}

func (r *blockRewardsMarshaling) UnmarshalJSON(data []byte) error {
	var blocksRewards [][]*hexutil.Big
	if err := json.Unmarshal(data, &blocksRewards); err != nil {
		return err
	}

	var result [][]*big.Int
	for _, blockRewards := range blocksRewards {
		var iBlockRewards []*big.Int
		for _, item := range blockRewards {
			iBlockRewards = append(iBlockRewards, item.ToInt())
		}

		result = append(result, iBlockRewards)
	}
	*r = blockRewardsMarshaling(result)
	return nil
}

type feeHistoryMarshaling struct {
	OldestBlock      *hexutil.Big           `json:"oldestBlock"`
	Reward           blockRewardsMarshaling `json:"reward,omitempty"`
	BaseFee          []*hexutil.Big         `json:"baseFeePerGas,omitempty"`
	GasUsedRatio     []float64              `json:"gasUsedRatio"`
	BlobBaseFee      []*hexutil.Big         `json:"baseFeePerBlobGas,omitempty"`
	BlobGasUsedRatio []float64              `json:"blobGasUsedRatio,omitempty"`
}

type BlockNumber = rpc.BlockNumber
type BlockNumberOrHash rpc.BlockNumberOrHash
type Transaction = ethtypes.Transaction
type Subscription = ethereum.Subscription

const (
	SafeBlockNumber      = rpc.SafeBlockNumber
	FinalizedBlockNumber = rpc.FinalizedBlockNumber
	PendingBlockNumber   = rpc.PendingBlockNumber
	LatestBlockNumber    = rpc.LatestBlockNumber
	EarliestBlockNumber  = rpc.EarliestBlockNumber
)

func NewBlockNumber(blockNumber int64) BlockNumber {
	return BlockNumber(blockNumber)
}

func (bnh *BlockNumberOrHash) UnmarshalJSON(data []byte) error {
	return (*rpc.BlockNumberOrHash)(bnh).UnmarshalJSON(data)
}

func (bnh BlockNumberOrHash) MarshalJSON() ([]byte, error) {
	if bnh.BlockNumber != nil {
		return json.Marshal(bnh.BlockNumber)
	}
	return json.Marshal(rpc.BlockNumberOrHash(bnh))
}

func (bnh *BlockNumberOrHash) Number() (BlockNumber, bool) {
	return (*rpc.BlockNumberOrHash)(bnh).Number()
}

func (bnh *BlockNumberOrHash) String() string {
	return (*rpc.BlockNumberOrHash)(bnh).String()
}

func (bnh *BlockNumberOrHash) Hash() (common.Hash, bool) {
	return (*rpc.BlockNumberOrHash)(bnh).Hash()
}

func BlockNumberOrHashWithNumber(blockNr BlockNumber) BlockNumberOrHash {
	return (BlockNumberOrHash)(rpc.BlockNumberOrHashWithNumber(blockNr))
}

func BlockNumberOrHashWithHash(hash common.Hash, canonical bool) BlockNumberOrHash {
	return (BlockNumberOrHash)(rpc.BlockNumberOrHashWithHash(hash, canonical))
}

func TxTypePtr(txType int) *uint8 {
	u := uint8(txType)
	return &u
}
