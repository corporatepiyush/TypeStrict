const A=Buffer.from("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/");
const enc=d=>{const o=[];for(let i=0;i<d.length;i+=3){const n=(d[i]<<16)|((d[i+1]||0)<<8)|(d[i+2]||0);o.push(A[n>>18],A[(n>>12)&63],A[(n>>6)&63],A[n&63]);}return Buffer.from(o);};
const val=c=>c>=65&&c<=90?c-65:c>=97&&c<=122?c-71:c>=48&&c<=57?c+4:c===43?62:63;
const dec=t=>{const o=[];for(let i=0;i<t.length;i+=4){const n=(val(t[i])<<18)|(val(t[i+1])<<12)|(val(t[i+2])<<6)|val(t[i+3]);o.push((n>>16)&255,(n>>8)&255,n&255);}return Buffer.from(o);};
const data=Buffer.from(Array.from({length:300000},(_,i)=>(i*31+7)&255));let total=0,text;
for(let n=20;;n--){text=enc(data);const back=dec(text);if(n<=0)break;if(back.equals(data))total+=back.length;}console.log(`${total} ${text.length} ${text.toString().slice(0,16)}`);
