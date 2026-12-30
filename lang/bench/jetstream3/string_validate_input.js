"use strict";
const letters = [
  "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m",
  "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z",
];
const digits = ["0", "1", "2", "3", "4", "5", "6", "7", "8", "9"];

const emailRe = /^(?<user>[a-zA-Z0-9._-]+)@(?<host>[a-zA-Z0-9_-]+)(?<subhost>\.?[a-zA-Z0-9_-]*)\.(?<tld>[a-zA-Z]{2,3})$/;
const usernameRe = /^(?<name>[a-z]{6})$/;
const zipValidRe = /^(?<digits>[0-9]{1,5})$/;

let seed = 1234567;
function nextSeed() {
  seed = (seed * 48271 + 12345) % 2147483647;
  return seed;
}

function makeName(n) {
  let tmp = "";
  for (let i = 0; i < n; i++) {
    const s = nextSeed();
    tmp += letters[(s >> 16) % 26];
  }
  return tmp;
}

function makeNumber(n) {
  let tmp = "";
  for (let i = 0; i < n; i++) {
    const s = nextSeed();
    tmp += digits[(s >> 16) % 9];
  }
  return tmp;
}

const N = 50000;
let validEmails = 0;
let invalidEmails = 0;
let validUsers = 0;
let resultChars = 0;

for (let k = 0; k < N; k++) {
  const username = makeName(6);
  if (usernameRe.test(username)) validUsers++;
  const email = (k % 2 !== 0) ? username + "@mac.com" : username + "(at)mac.com";
  const matched = emailRe.test(email);
  const msg = matched
    ? email + " appears to be a valid email address."
    : email + " does NOT appear to be a valid email address.";
  if (matched) validEmails++;
  else invalidEmails++;
  resultChars += 1 + msg.length;
}

let validZips = 0;
let invalidZips = 0;
let badCharCount = 0;

for (let s = 0; s < N; s++) {
  const zipBase = makeNumber(4);
  const zip = (s % 2 !== 0) ? zipBase + "xyz" : zipBase + "7";
  let zipGood = true;
  for (let i = 0; i < zip.length; i++) {
    const ch = zip.charCodeAt(i);
    if (ch < 48 || ch > 57) {
      zipGood = false;
      badCharCount++;
      resultChars += 1 + zip.length + 18;
    }
  }
  const tooLong = zipGood && zip.length > 5;
  const regexOk = zipValidRe.test(zip);
  const finalGood = zipGood && !tooLong && regexOk;
  if (tooLong) {
    resultChars += ("\n" + zip + " is longer than five characters.").length;
  } else if (finalGood) {
    resultChars += ("\n" + zip + " appears to be a valid ZIP code.").length;
  }
  if (finalGood) validZips++;
  else invalidZips++;
}

console.log(`${validEmails} ${invalidEmails} ${validUsers} ${validZips} ${invalidZips} ${badCharCount} ${resultChars} ${seed}`);
