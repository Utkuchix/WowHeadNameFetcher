# WOWHEAD NAME FETCHER

Helper tool to fetch names for spells for different locales to be used in [Outstanding Profession Capper](https://github.com/Utkuchix/Outstanding-Profession-Capper) addon for WoW 3.3.5 / WotLK.

# Supported flags

**f** or **filename** - path to profession lua file of the addon. Tool reads file and extract all used spell ids to fetch names for them.

**l** or **language** - language code used on wowhead website when it shows item info in your language you want to add.

# How to run tool

First you need to have latest version of golang installed. Then switch to the directory with this tool and run:

```
go mod tidy
```

it will install all required packages

Then you can run tool, using this command:

```
go run main.go -f e:/wow/Outstanding-Profession-Capper/Professions/Inscription.lua -l ru
```

It will create Inscription_ru.txt file in the current directory. You can then get content of this file and add to to constants.lua of the addon.
