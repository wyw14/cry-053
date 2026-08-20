# Bug reproduction

Two independent transactions begin together and commit different packages. The target test forces overlap with a start barrier and checks that both packages remain after the commits.
