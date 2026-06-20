# Example POW

基于 SHA256 的简单 Proof of Work（工作量证明）实践。

## 玩法

给定一个昵称，不断修改 nonce（从 0 开始递增），将 `昵称+nonce` 进行 SHA256 哈希运算，直到找到满足前导 N 个 `0` 的哈希值。前导 0 越多，难度越大，所需计算量呈指数增长。

## 使用方法

```bash
# 编译
go build -o pow main.go

# ./pow <昵称> <前导0的个数>
./pow Alice 4
./pow Bob 5
```

## 示例输出

```text
🔍 Mining for hash with 4 leading zero(s)...
   Nickname: Alice
   Target prefix: 0000

✅ Success!
   Time elapsed:   18.5ms
   Nonce:          25543
   Content (Hash input): Alice25543
   Hash (SHA256):  0000a1b2c3d4e5f6...
```

## 原理

每个 nonce 对应一次 SHA256 计算，找到符合条件的哈希相当于"挖矿"成功。这正是比特币等区块链系统 POW 共识机制的核心思想。

## License

MIT
