# Name Picker

Assigns names to people (for secret santa and the likes) whilst also considering that some people can't have other people. 

## How to generate names

Create a `config.json` file with a layout like this:

```json
{
    "names": [
        "H",
        "S",
        "E",
        "B",
        "M"
    ],
    "exclusions": [
        [
            "S",
            "H"
        ],
        [
            "H",
            "E"
        ],
        [
            "B",
            "M"
        ]
    ]
}
```

`names` is a list of all the participants, `exclusions` is a list of lists of people who can't have eachother. In this example, H and S can't have eachother, as with H and E, and B and M.

You can have multiple names in a group if 3 people can't have eachother. EG: H, S and E would mean nobody in that list can have eachother.

The names supplied will output something like this:

```
H: CANNOT have: S, E CAN have: B, M
S: CANNOT have: H CAN have: E, B, M
E: CANNOT have: H CAN have: S, B, M
B: CANNOT have: M CAN have: H, S, E
M: CANNOT have: B CAN have: H, S, E

Assigning names...

Successfully assigned all names:
H -> B
S -> E
E -> M
B -> H
M -> S
```

If there's a deadlock somewhere, it'll tell you it can't assign names.