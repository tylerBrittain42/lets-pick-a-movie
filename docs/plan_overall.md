# Overall Plan

## Immediate notes

- **Current focus (2026-12-21): CI/CD + VPS**, see `plan_devops.md`. Start at D1.
- Auth and the features below continue after D4 (first automated deploy).

## Unsorted

## Done

- Auth stuff
  - user create page

## WIP

- user login page

- Auth stuff
  - user database hash
  - post handler for login
  - session stuff
  - test with a private page

## High

1. Auth stuff
1. user stuff
1. add to personal list

## Mid

1. look into firm service controller divide
1. look into dao/repository divide
1. figure out how to test all of this

1. figure out better testing strategy
1. 'create movie' page(not wire ability to add to list)
1. Admin page(adjacent to auth)
1. crud(as needed)
1. upload csv
1. Create person page(with ability to remove from list)
1. find overlapping movies page
1. find overlapping movies service
1. create movie input page
1. search page(and header)
1. close gracefully(https://victoriametrics.com/blog/go-graceful-shutdown/)
   1. waiting until I have things to actually shutdown
1. movie page(add to list)

## Low

1. add multi-genre support
1. handle better logs(slog + write to file or something for when live)
1. reset password handler
1. filter for list
1. source movie info when not recognized
1. paginate view-all
1. separate dao and repo levels
   1. read book

## Maybe

- make site look nice

## Done

1. Create stub pages
1. need to generate template
   1. create overall page
   1. create single template
   1. put together using templ
1. view all movies

# ref

https://github.com/VictoriqueMoe/umineko_city_of_books/blob/main/docs/ARCHITECTURE.md
