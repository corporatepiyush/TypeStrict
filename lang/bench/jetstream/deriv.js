const c=v=>({t:0,v}),x={t:1};const isC=(e,v)=>e.t===0&&e.v===v;
const add=(l,r)=>isC(l,0)?r:isC(r,0)?l:{t:2,l,r};const mul=(l,r)=>isC(l,0)||isC(r,0)?c(0):isC(l,1)?r:isC(r,1)?l:{t:3,l,r};
const d=e=>e.t===0?c(0):e.t===1?c(1):e.t===2?add(d(e.l),d(e.r)):add(mul(d(e.l),e.r),mul(e.l,d(e.r)));
const size=e=>e.t<2?1:size(e.l)+size(e.r)+1;
const value=(e,at)=>e.t===0?BigInt(e.v):e.t===1?at:e.t===2?BigInt.asIntN(64,value(e.l,at)+value(e.r,at)):BigInt.asIntN(64,value(e.l,at)*value(e.r,at));
const power=n=>n<=0?c(1):mul(add(x,c(n)),power(n-1));
let s=0,vals=0n,memo=null;for(let n=2000;;n--){const r=d(d(d(power(9))));if(n<=0)break;s+=size(r);if(memo===null)memo=value(r,3n);vals=BigInt.asIntN(64,vals+memo);}console.log(`${s} ${vals}`);
