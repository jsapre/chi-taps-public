grep "UpdateNote" app.log | grep -ho '"time_ms":[0-9]*,' | grep -o '[0-9]*' | sort -n

grep "CreateNote" app.log | grep -ho '"time_ms":[0-9]*,' | grep -o '[0-9]*' | sort -n

grep -ho '"status":[0-9]*,'  app.log | grep -ho '[0-9]*' | sort -n | uniq

grep "CreateNote" app.log | wc -l

grep "UpdateNote" app.log | wc -l


grep '"status":500' app.log  | grep -ho '"op":"[a-zA-Z]*",' | sort | uniq



for db in shard{1..10}.db; do   
    echo "Vacuuming $db";   
    sqlite3 "$db" "
    PRAGMA wal_checkpoint(FULL);
    VACUUM;
    "; done