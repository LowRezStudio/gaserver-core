[ ] Strings ending with `_MSG_ID` should be read as an UINT and not a String !!
[x] refactor the entry.Marshal() function to be able to determine the size of any int

# Logs
```cpp
C:\Users\amnesia\Desktop\Paladins\paserver\cmd\paserver>go run .
Loaded 3733 fields and 1085 function
Server listening on 127.0.0.1:9000
Received HELLO packet, key: 3d66d0b59e1bd6dd1fe4047b3435b42cbc9230b4cca20ba8deaf04cdd1ecb6cc, iv: 475320b58066f0ce
unknown function hash: 0x7EDD5DCC No handler found for function
unknown function hash: 0x7EDD5DCC Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"","entry_count":0}
No handler found for function CLAN_GET_INITIAL_INFO
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"CLAN_GET_INITIAL_INFO","entry_count":0}
No handler found for function REQUEST_FULL_CONFIGS
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"REQUEST_FULL_CONFIGS","entry_count":0}
No handler found for function GET_QUESTS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_QUESTS","entry_count":0}
No handler found for function GET_QUEST_SPECIAL_EVENTS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_QUEST_SPECIAL_EVENTS","entry_count":0}
No handler found for function GET_CHALLENGE_QUESTS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_CHALLENGE_QUESTS","entry_count":0}
No handler found for function GET_ITEM_QUESTS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_ITEM_QUESTS","entry_count":0}
No handler found for function UPDATE_PLAYER_CLIENT
Unmarshalled packet: {"size":33,"encrypted":2049,"function_name":"UPDATE_PLAYER_CLIENT","entry_count":2,"entries":{"DATA_SET_CHAR_PROFILES":{"dataset":{},"type":"DataSet"},"PLAYER_ID":{"value":40064771073,"dataset":{},"type":"PlayerId"}}}
No handler found for function GET_COMMENDED_PLAYERS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_COMMENDED_PLAYERS","entry_count":0}
No handler found for function PLAYER_SVC_CHARACTER_LIST
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"PLAYER_SVC_CHARACTER_LIST","entry_count":0}
No handler found for function UPDATE_PLAYER_INPUT_TYPE
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"UPDATE_PLAYER_INPUT_TYPE","entry_count":1,"entries":{"INPUT_TYPE":{"value":1,"dataset":{},"type":"Int"}}}
No handler found for function UPDATE_PLAYER_CROSSPLAY_RULES
Unmarshalled packet: {"size":23,"encrypted":2049,"function_name":"UPDATE_PLAYER_CROSSPLAY_RULES","entry_count":2,"entries":{"ALLOW_CROSSPLAY_FLAG_CLIENT_TYPE":{"value":1,"dataset":{},"type":"Byte"},"ALLOW_CROSSPLAY_FLAG_INPUT_TYPE":{"value":1,"dataset":{},"type":"Byte"}}}
No handler found for function UPDATE_PLAYER_INPUT_TYPE
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"UPDATE_PLAYER_INPUT_TYPE","entry_count":1,"entries":{"INPUT_TYPE":{"value":1,"dataset":{},"type":"Int"}}}
No handler found for function UPDATE_PLAYER_CROSSPLAY_RULES
Unmarshalled packet: {"size":23,"encrypted":2049,"function_name":"UPDATE_PLAYER_CROSSPLAY_RULES","entry_count":2,"entries":{"ALLOW_CROSSPLAY_FLAG_CLIENT_TYPE":{"value":1,"dataset":{},"type":"Byte"},"ALLOW_CROSSPLAY_FLAG_INPUT_TYPE":{"value":1,"dataset":{},"type":"Byte"}}}
unknown function hash: 0x5D37A111 No handler found for function
unknown function hash: 0x5D37A111 Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"","entry_count":1,"entries":{"OPERATION":{"value":0,"dataset":{},"type":"Int"}}}
No handler found for function UPDATE_PLAYER_CLIENT
Unmarshalled packet: {"size":33,"encrypted":2049,"function_name":"UPDATE_PLAYER_CLIENT","entry_count":2,"entries":{"DATA_SET_CHAR_PROFILES":{"dataset":{},"type":"DataSet"},"PLAYER_ID":{"value":40064771073,"dataset":{},"type":"PlayerId"}}}
No handler found for function CLIENT_PROCESS_PORTAL_INVENTORY
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"CLIENT_PROCESS_PORTAL_INVENTORY","entry_count":1,"entries":{"PORTAL_ID":{"value":16,"dataset":{},"type":"Int"}}}
No handler found for function CLIENT_PROCESS_PORTAL_INVENTORY
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"CLIENT_PROCESS_PORTAL_INVENTORY","entry_count":1,"entries":{"PORTAL_ID":{"value":14,"dataset":{},"type":"Int"}}}
No handler found for function CLIENT_PROCESS_PORTAL_INVENTORY
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"CLIENT_PROCESS_PORTAL_INVENTORY","entry_count":1,"entries":{"PORTAL_ID":{"value":29,"dataset":{},"type":"Int"}}}
No handler found for function CLIENT_PROCESS_PORTAL_INVENTORY
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"CLIENT_PROCESS_PORTAL_INVENTORY","entry_count":1,"entries":{"PORTAL_ID":{"value":4,"dataset":{},"type":"Int"}}}
No handler found for function CLIENT_PROCESS_PORTAL_INVENTORY
Unmarshalled packet: {"size":20,"encrypted":2049,"function_name":"CLIENT_PROCESS_PORTAL_INVENTORY","entry_count":1,"entries":{"PORTAL_ID":{"value":20,"dataset":{},"type":"Int"}}}
No handler found for function FRIEND_GET_LIST
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"FRIEND_GET_LIST","entry_count":0}
No handler found for function SERVER_STATUS
Unmarshalled packet: {"size":29,"encrypted":2049,"function_name":"SERVER_STATUS","entry_count":3,"entries":{"DATA_SET":{"dataset":{},"type":"DataSet"},"GROUP_TYPE":{"value":1,"dataset":{},"type":"Int"},"MATCHMGR_UPDATE_VERSION":{"value":0,"dataset":{},"type":"Int"}}}
No handler found for function GET_TICKET_INFO
Unmarshalled packet: {"size":15,"encrypted":1,"function_name":"GET_TICKET_INFO","entry_count":2,"entries":{"GROUP_TYPE":{"value":1,"dataset":{},"type":"Int"},"NEEDS_FILLING_FLAG":{"value":1,"dataset":{},"type":"Byte"}}}
unknown function hash: 0xDA7DC528 No handler found for function
unknown function hash: 0xDA7DC528 Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"","entry_count":0}
No handler found for function REQUEST_FULL_ACTIVITIES
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"REQUEST_FULL_ACTIVITIES","entry_count":0}
No handler found for function REQUEST_PLAYER_ACTIVITIES
Unmarshalled packet: {"size":27,"encrypted":1,"function_name":"REQUEST_PLAYER_ACTIVITIES","entry_count":2,"entries":{"PLAYER_ID":{"value":40064771073,"dataset":{},"type":"PlayerId"},"PUBLIC_FLAG":{"dataset":{},"type":"String","value":"y"}}}
unknown function hash: 0x77618CD2 No handler found for function
unknown function hash: 0x77618CD2 Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"","entry_count":0}
No handler found for function REQUEST_HISTORY_AGGREGATE
Unmarshalled packet: {"size":32,"encrypted":1,"function_name":"REQUEST_HISTORY_AGGREGATE","entry_count":3,"entries":{"FULL_FLAG":{"dataset":{},"type":"String","value":"y"},"PLAYER_ID":{"value":40064771073,"dataset":{},"type":"PlayerId"},"PROFILE_ID":{"value":0,"dataset":{},"type":"Int"}}}
No handler found for function REQUEST_REDEEMABLE_ACQUISITIONS
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"REQUEST_REDEEMABLE_ACQUISITIONS","entry_count":0}
No handler found for function GET_PROFILE_CLASSES
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"GET_PROFILE_CLASSES","entry_count":0}
No handler found for function GET_PROFILE_CLASS_SKINS
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"GET_PROFILE_CLASS_SKINS","entry_count":0}
No handler found for function GET_PROFILE_CLASS_VOICE_PACKS
Unmarshalled packet: {"size":7,"encrypted":1,"function_name":"GET_PROFILE_CLASS_VOICE_PACKS","entry_count":0}
No handler found for function GET_DYNAMIC_BUNDLE_VENDOR
Unmarshalled packet: {"size":15,"encrypted":2049,"function_name":"GET_DYNAMIC_BUNDLE_VENDOR","entry_count":0}
Error unmarshalling packet: packet data is too short
Error unmarshalling packet: packet data is too short
```