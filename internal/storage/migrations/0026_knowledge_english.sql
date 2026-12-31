-- English words are found in all their forms now, and numbers however they are grouped. What was read before is brought up to date in the background.
UPDATE knowledge_source SET stale = 1 WHERE error_code = '';
