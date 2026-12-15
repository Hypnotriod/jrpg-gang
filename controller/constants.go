package controller

import "time"

const GUEST_USER_NICKNAME_REGEX string = `^Guest [0-9]+$`
const USER_NICKNAME_REGEX string = `^[a-zA-Z0-9][a-zA-Z0-9-_ ]{2,18}[a-zA-Z0-9]$`
const CHAT_MAX_MESSAGES uint = 50
const CHAT_MAX_MESSAGE_LENGTH uint = 128
const CHAT_MESSAGE_RATE uint = 2
const CHAT_MESSAGE_RATE_DURATION time.Duration = 5 * time.Second

const ITEMS_CONFIG_PATH string = "./configuration/items_config.json"
const UNITS_CONFIG_PATH string = "./configuration/units_config.json"
const SHOP_CONFIG_PATH string = "./configuration/shop_config.json"
const QUESTS_CONFIG_PATH string = "./configuration/quests_config.json"
const MERCENARIES_CONFIG_PATH string = "./configuration/mercenaries_config.json"
const SCENARIO_CONFIG_PATH string = "./configuration/scenarios_config.json"
const JOBS_CONFIG_PATH string = "./configuration/jobs_config.json"
