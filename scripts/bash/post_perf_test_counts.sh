grep "UPD_N" app.log | grep -ho '"duration_ms":[0-9]*,' | grep -o '[0-9]*' | sort -n

grep "CRE_N" app.log | grep -ho '"duration_ms":[0-9]*,' | grep -o '[0-9]*' | sort -n

grep -ho '"status":[0-9]*,'  app.log | grep -ho '[0-9]*' | sort -n | uniq

grep "CRE_N" app.log | wc -l

grep "UPD_N" app.log | wc -l

grep '"status":429' app.log  | wc -l

grep '"status":500' app.log  | grep -ho '"op":"[a-zA-Z]*",' | sort | uniq

grep -ho '"# of notes":[0-9]*'  app.log | grep -ho '[0-9]*' | sort -n | uniq

for db in shard{1..10}.db; do   
    echo "Vacuuming $db";   
    sqlite3 "$db" "
    PRAGMA wal_checkpoint(FULL);
    VACUUM;
    "; done