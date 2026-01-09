-- Queries for SQLite
-- Use dbeaver to run these queries on the empty database notes_router.db
-- In the connection config initialize with the following: ( replace the path with your own)
attach database '/Users/jsapre/projects/temp/deployment_2026/data/shard1.db' as shard1;
attach database '/Users/jsapre/projects/temp/deployment_2026/data/shard2.db' as shard2;
attach database '/Users/jsapre/projects/temp/deployment_2026/data/shard3.db' as shard3;
attach database '/Users/jsapre/projects/temp/deployment_2026/data/shard4.db' as shard4;

-- Query to find all users and their folders and notes in them across all shards
SELECT 'shard1' as shard, u.username, f.name , n.title, n.is_binary, length(n.body_text_enc ) as text_len, length(n.body_binary_enc) as bin_len, n.keywords, n.mime_type 
from shard1.users u left join shard1.folders f on u.id = f.user_id left join shard1.notes n on f.id   = n.folder_id 
union all
SELECT 'shard2' as shard, u.username, f.name , n.title, n.is_binary, length(n.body_text_enc ) as text_len, length(n.body_binary_enc) as bin_len, n.keywords, n.mime_type 
from shard2.users u left join shard2.folders f on u.id = f.user_id left join shard2.notes n on f.id   = n.folder_id   
union all
SELECT 'shard3' as shard, u.username, f.name , n.title, n.is_binary, length(n.body_text_enc ) as text_len, length(n.body_binary_enc) as bin_len, n.keywords, n.mime_type 
from shard3.users u left join shard3.folders f on u.id = f.user_id left join shard3.notes n on f.id   = n.folder_id   
union all
SELECT 'shard4' as shard, u.username, f.name , n.title, n.is_binary, length(n.body_text_enc ) as text_len, length(n.body_binary_enc) as bin_len, n.keywords, n.mime_type 
from shard4.users u left join shard4.folders f on u.id = f.user_id left join shard4.notes n on f.id   = n.folder_id 
order by shard, u.username, f.name, n.title
;  

-- Query to count users in each shard
SELECT 'shard1' as shard, count(*) as user_count from shard1.users
union all
SELECT 'shard2' as shard, count(*) as user_count from shard2.users
union all
SELECT 'shard3' as shard, count(*) as user_count from shard3.users
union all
SELECT 'shard4' as shard, count(*) as user_count from shard4.users;