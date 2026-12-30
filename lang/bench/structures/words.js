const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu","pre","an","ter","ing","o","s"];
const spell=n=>n<16?S[n&15]:spell((n>>4)-1)+S[n&15];const word=i=>spell((i*7919)%60013);const mix=(h,v)=>(h*131+v)%1000000007;
