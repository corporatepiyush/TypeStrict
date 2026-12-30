const crypto=require('crypto');const K=[],S=[7,12,17,22,5,9,14,20,4,11,16,23,6,10,15,21];for(let i=0;i<64;i++)K[i]=Math.floor(Math.abs(Math.sin(i+1))*4294967296)|0;
function md5(msg){const len=msg.length,pad=(119-len%64)%64,d=Buffer.alloc(len+1+pad+8);msg.copy(d);d[len]=128;d.writeUInt32LE((len*8)>>>0,d.length-8);
let a0=0x67452301,b0=0xefcdab89|0,c0=0x98badcfe|0,d0=0x10325476;const M=new Int32Array(16);for(let f=0;f<d.length;f+=64){for(let i=0;i<16;i++)M[i]=d.readInt32LE(f+4*i);let a=a0,b=b0,c=c0,dd=d0;
for(let i=0;i<64;i++){let F,g;const q=i>>4;if(q===0){F=(b&c)|(~b&dd);g=i;}else if(q===1){F=(dd&b)|(~dd&c);g=(5*i+1)&15;}else if(q===2){F=b^c^dd;g=(3*i+5)&15;}else{F=c^(b|~dd);g=(7*i)&15;}
const x=(a+F+K[i]+M[g])|0,r=S[q*4+(i&3)];const t=dd;dd=c;c=b;b=(b+((x<<r)|(x>>>(32-r))))|0;a=t;}a0=(a0+a)|0;b0=(b0+b)|0;c0=(c0+c)|0;d0=(d0+dd)|0;}
const o=Buffer.alloc(16);[a0,b0,c0,d0].forEach((v,i)=>o.writeInt32LE(v,4*i));return o;}
let d=Buffer.from("seed");for(let i=0;i<50000;i++)d=md5(Buffer.concat([d,d,d,d]));console.log(md5(Buffer.from("abc")).toString('hex'),d.toString('hex'));
