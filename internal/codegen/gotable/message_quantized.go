package gotable

// A float-free reader must still validate foreign quantized entries (§3.3).
// These integer operations reproduce the two binary32 roundings in the
// announcement's (high-low)/resolution, without allocating or decoding values.
// Only the index count is needed to validate and skip the foreign payload.
const goMessageQuantizedCountSource = `
func tableMessageShiftJam(v uint64, n int) uint64 {
 if n<=0{return v};if n>=64 {if v!=0{return 1};return 0}
 lost:=v&((uint64(1)<<uint(n))-1);v>>=uint(n);if lost!=0{v|=1};return v
}
func tableMessageRealParts(raw uint32)(m uint64,e int) {
 m=uint64(raw&0x7fffff);e=int(raw>>23&255)-150
 if raw&0x7f800000!=0 {return m|0x800000,e}
 e=-149;if m==0{return 0,e};for m<0x800000 {m<<=1;e--};return m,e
}
func tableMessageRoundReal(m uint64,e int) uint32 {
 if m==0{return 0}
 for m>=0x8000000 {m=tableMessageShiftJam(m,1);e++}
 for m<0x4000000 {m<<=1;e--}
 if e< -149 {m=tableMessageShiftJam(m,-149-e);e=-149}
 tail:=m&7;m>>=3;if tail>4||tail==4&&m&1!=0{m++}
 if m>=0x1000000 {m>>=1;e++}
 if e>104{return 0x7f800000}
 if m<0x800000{return uint32(m)}
 return uint32(e+150)<<23|uint32(m)&0x7fffff
}
func tableMessageRealOrder(raw uint32) uint32 {
 if raw&0x7fffffff==0{raw=0}
 if raw&0x80000000!=0{return ^raw};return raw|0x80000000
}
func tableMessageQuantizedCount(lo,hi,res uint32)(uint32,bool) {
 if lo&0x7f800000==0x7f800000||hi&0x7f800000==0x7f800000||res&0x7fffffff>0x7f800000||res&0x80000000!=0||res&0x7fffffff==0||tableMessageRealOrder(lo)>=tableMessageRealOrder(hi){return 0,false}
 a,ea:=tableMessageRealParts(hi);b,eb:=tableMessageRealParts(lo)
 // hi + (-lo), aligning with guard, round and sticky bits. Since hi>lo,
 // the result is positive, even when both original endpoints are negative.
 negativeA:=hi&0x80000000!=0;negativeB:=lo&0x80000000==0
 if ea<eb {a,b=b,a;ea,eb=eb,ea;negativeA,negativeB=negativeB,negativeA}
 a<<=3;b=tableMessageShiftJam(b<<3,ea-eb)
 var sum uint64
 if negativeA==negativeB {sum=a+b} else if negativeA {sum=b-a} else {sum=a-b}
 delta:=tableMessageRoundReal(sum,ea);if delta&0x7f800000==0x7f800000{return 0,false}
 if res==0x7f800000{return 1,true}
 a,ea=tableMessageRealParts(delta);b,eb=tableMessageRealParts(res)
 numerator:=a<<26;quotient:=numerator/b;if numerator%b!=0{quotient|=1}
 values:=tableMessageRoundReal(quotient,ea-eb-23)
 if values&0x7f800000==0x7f800000{return 0,false}
 if values<0x3f800000 {values=0x3f800000} else if values>0x4f7fffff {values=0x4f7fffff}
 m,e:=tableMessageRealParts(values);if e>=0{return uint32(m<<uint(e)),true}
 divisor:=uint64(1)<<uint(-e);return uint32((m+divisor-1)/divisor),true
}
`
