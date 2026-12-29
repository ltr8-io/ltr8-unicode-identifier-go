# ltr8-unicode-identifier-go - Unicode identifiers

A Go package, `identifier`, that answers the identifier properties of UAX #31, the normalization
forms of UAX #15, and the profiles, skeletons, restriction levels and collisions of UTS #39, and
reads and writes an identifier with a format that refuses with a rule and a byte index.

`props.go` is the properties, asked of the Go's own `unicode` tables where it has them and of a
table where it has not (`scripts.go`, the scripts and their extensions; `joiner.go`, the contexts of
a joiner). `normalize.go` is the forms: `golang.org/x/text/unicode/norm`'s, and the library's own
where a run of marks passes 30. `profile.go` is the profile, `format.go` the options, the `Format`,
its reads and its write and the two refusal interfaces, and `scan.go` the limits a text is judged by
before its form, over a `string` or a `[]byte` alike. `security.go` is the mechanisms of UTS #39,
`errors.go` the library's errors, `text.go` the text form of each named value, and `version.go` the
versions of Unicode and the `Unicode` of each. The tables are generated: `internal/gen` writes every
`tables_*.go` from the hub's `ucd/` directory, and CI writes them again and compares. No table is
edited by hand.

`README.md` is the account a consumer reads.

This repository is the Go port of the ltr8-unicode-identifier project, one library in several
languages, managed from its hub, `../ltr8-unicode-identifier`
([ltr8-io/ltr8-unicode-identifier](https://github.com/ltr8-io/ltr8-unicode-identifier)). The hub
holds what every port shares:

- the issues, for every port: this repository takes none and keeps no list of outstanding work;
- `ucd/` - the Unicode data files that the tables here are generated from;
- `conformance/` - the stated cases of a read, and the comparison of the ports' answers;
- `docs/answers.md`, `docs/parser.md` - what each question answers, and what a parser refuses;
- `docs/surface.md` - each question's name in each language;
- `docs/differences.md` - the differences that are deliberate;
- `docs/adding-a-port.md` - what a port is to take care of, and `docs/releasing.md`.

Six rules are the project's:

- **No port is the reference.** Where two ports differ is settled by UAX #31, UAX #15 and UTS #39,
  and never by what another port answers. What the hub does not answer is asked there.
- **The value's type is the host's, where it has one**: a text is a `string`, a code point a
  `rune`. What no host type holds is the library's own: `Profile`, `Format`, `Unicode`.
- **A read refuses with a typed error** that carries a stable rule and an index: `*SyntaxError`,
  `*ConstraintError`, `*LimitError`, or the caller's own, which a `ReadRefusal` makes. They are the
  contract between ports; the message is this port's own. The library's are a `ParserError`, which
  only they implement (`TestARefusalIsAParserError`).
- **A change starts from an issue at the hub**, which a commit and a pull request name as
  `Refs ltr8-io/ltr8-unicode-identifier#N` and never close: an issue that names ports is closed at
  the hub, when its fix is released in every port it names. No issue is opened here, and no pull
  request is taken from outside the project (`CONTRIBUTING.md`).
- **The `MAJOR.MINOR` is the project's**, the same in every port, and the patch is this port's own.
  No file of the build holds this module's version: a Go module's version is its tag, and the owner
  agrees one first.
- **What turns on Unicode follows the Go that builds the program**, and no version is fixed.

## Build

**This list is the CI job, in order** (`.github/workflows/ci.yml`).

```bash
./scripts/fetch-references.sh      # the hub's data, suite and tools, and NormalizationTest.txt
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
go run ./internal/gen -check       # the tables are what the generator writes
go test ./...
go test -race -run 'TestDecodingIntoAUnicodeChangesNoOther|TestAFormatIsSharedByGoroutines' .
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...           # where an int has 32 bits; it runs on x86 alone
```

CI runs the job on Go 1.26.0, the oldest `go.mod` admits and of Unicode 15.0, named `Go 1.26`, and
on the newest 1.27, of Unicode 17.0, named `Go 1.27`. `GOTOOLCHAIN=go1.26.0 go test ./...` runs
another Go than the one installed. `GOARCH=386 go test` does not run on darwin: there,
`GOOS=linux GOARCH=386 go vet .` and `go test -c` check that the tests compile, and the run is CI's.
`go run ./internal/gen` writes the tables again after the hub pin moves.
`go test -run '^$' -bench .` times the dearest texts, and a row checks the answer of what it times
before the clock.

The data and the suite are pinned by one commit in `scripts/fetch-references.sh`, which writes it
to the checkout's `PIN`, and moving it is a change like any other. **A suite that is not fetched
fails the tests**, and is never skipped. The reader's plants run the hub's own tool on `python3`,
or on the Python that `LTR8_HUB_TOOLS_PYTHON` names, of 3.13 or later; a tool that fails fails the
test. `LTR8_HUB_UNICODE_IDENTIFIER` names another checkout of the hub, so that this port is tested
on a change to the suite before the pin moves. A text that the fuzzing finds at fault is written to
`testdata/fuzz/`, and is committed with the fix.

## A change

All work goes through a pull request: a branch off `main`, a pull request against `main`, and
nothing committed to `main` directly. A commit to a branch waits for nothing. A pull request of
code is assessed by an agent that did not write it. The manager merges it.

Before a pull request, run these and report the results:

1. **The CI job, every step and in its order** (Build), on both versions of Go. Count the cases the
   suite's reader ran, and those it skipped, on each.
2. **A rule that an invariant names is broken, and its test is seen to fail.** A fix's test fails
   without the fix. Breaks are planted in a copy, in a directory named for this port.
3. **Comments in every edited file say why, never what** (Conventions).
4. **`README.md`, `CHANGELOG.md` and the invariants below say what the library now does.** A figure
   of the README is measured again after the last change to the code.
5. **A change to the surface is a change to the hub's `docs/surface.md` too**, and a difference
   from the other ports is an entry of its `docs/differences.md`.

A commit ends with `Refs ltr8-io/ltr8-unicode-identifier#N`, then the co-author line. CI is matched
to the head commit: `gh run list --commit "$(git rev-parse HEAD)"`.

## Releasing

A release waits for the owner's word. **A tag `vX.Y.Z` is the release**: there is no registry to
hold it for a review, and Go's module proxy keeps for good the first copy it is asked for. So no tag
is made here before that word. A Go port is tagged with a minor or major version only when every
port of the project is ready, and with a patch when it is ready itself. The steps are the standards'
`docs/port-setup.md`, Go, Release, and here:

1. A change gives `CHANGELOG.md`'s section its version and the day, and takes "Nothing is released"
   from the README, putting the `go get` line in its place. No file of the build changes: `go.mod`
   has no version, and no field for a home page, which the README names
   (`https://ltr8.io/unicode-identifier/go`). What is wrong in it cannot be mended after the tag.
2. CI is green for that change's commit on `main`, matched by SHA, and that commit is the one
   tagged.
3. `ltr8.io` serves the `go-import` tag for `ltr8.io/unicode-identifier`, and this port's
   dependency `ltr8.io/unicode-units` is released, before the first tag.
4. The owner pushes the tag `v<version>`, which is the release. There is no `release.yml`, since a
   workflow on a tag comes after it is public. A tag is never moved or used again.
5. After it, the proxy is asked once, which lists the version and brings it to pkg.go.dev:
   `GOPROXY=proxy.golang.org go list -m ltr8.io/unicode-identifier@v<version>`.

## Conventions

- Go 1.26.0, and two dependencies, which `go.sum` pins
  (`TestTheDependenciesAreTheFamilyAndNormalization`). `ltr8.io/unicode-units` v1.0.1, of the ltr8
  family, counts the input ceiling and the value's lengths in code points and finds where a text is
  no UTF-8; only `scan.go` imports it. `golang.org/x/text`, for the forms alone, is the one outside
  the family, which the standards' `docs/unicode-identifier-ports.md` allows. No `unsafe` and no
  `reflect` outside the tests.
- **A comment says why, never what.** Present tense, current contract: no dates, no "used to", no
  "no longer". A doc comment of the public surface is the one place a comment says what.
- A behaviour is pinned by a test that asserts results exactly, and a message is compared whole.
- No test reads a clock to decide: a rule that a read looks no further than a place is held by a
  text that faults where it is read. A time is measured by a benchmark.
- No literal control, BOM, NEL, LS, PS, combining or invisible character in source or tests: an
  escape (`TestNoLiteralControlCharacters`).
- Prose wraps at 100 columns, tables and URLs apart. `gofmt` wraps no line, so the length of a
  comment is held by `TestLinesAreWithin100Columns`.
- The least is public (`TestThePublicSurface`): a function can be added after 1.0.0 and not
  removed, and each exported name has a doc comment.
- A position that is none is -1, and says so where it is documented. An index outside a text
  panics, as slicing does, and a format's range with a message of its own; one inside a character
  is a byte that is no UTF-8.
- A function that holds a large array is `//go:noinline`, and no hash table of untrusted text is
  of the library's own: a `map` has a seeded hash.

## Invariants

Each is easy to break silently; the test that holds it is named.

- **Every case of the hub's suite runs and passes**, but the 55 of a lone surrogate, which a Go
  string cannot hold, and on a Go of Unicode 15.0 the 111 of a joiner, which no `XID_Continue` of
  15.0 admits (`TestTheSuitePasses`). The port declares that it lacks `lone_surrogates`, and the run
  declares `joiners` on a host of 15.0, as the hub's README has it of its own capability. It has
  `octets` and runs those 296 by every read. A `max_length` of 0 is a length set, which a format
  refuses, so the 4 cases that state one run as the refusals they are, and the hub's Allowed
  differences do not apply to this port. The suite is asked by the reader of case format version 3
  in `hubsuite/`, of package `hubsuite_test`, of tests alone. Its `adapter_test.go` is the one file
  of it that names this library: it states the library as the reader asks it, and the figures of
  the run at the pin, each entry point's questions exactly, of a host of 15.0 and of a later one.
  Every other file of `hubsuite/` is the same in every Go port of the family, and names no library
  (`TestTheSharedFilesNameNoLibrary`). Each case is asked of every read in each of its forms, a
  string, a range of one among octets of no UTF-8 and among characters the format reads, and octets
  whole, among others, with room past them and cut at their end; of the format of its options, of
  `Standard` where it has none, and of one made with the reader's caller refusals; of `Append` and
  `Writable`, into a destination with room and into a full one; and each value of a length refusal
  read again is written again. The line states every figure (`TestTheLineStatesEveryFigure`). The
  figures are those a count of the case files makes (`TestTheFiguresAreCountedFromTheCases`), and a
  run is held to them exactly (`TestTheFiguresOfTheAdapterAreHeld`). The suite is at its pin, and a
  checkout at another commit or of none is a fault, never a skip; a git checkout is held by its
  HEAD and its status (`TestACheckoutAtAnotherCommitOrNoneIsAFault`,
  `TestAGitCheckoutIsHeldByItsCommitAndItsStatus`, `TestTheEnvironmentNamesACheckoutHeldToThePin`,
  `TestTheScriptFetchesThePin`, `TestNoTestIsSkipped`). The shared `TestMain` refuses a `-run` or
  a `-skip` that leaves out `TestTheSuitePasses`, and `-short`, so that one test is run beside it,
  as `go test -run 'TestTheSuitePasses|TestName' ./hubsuite/`
  (`TestASelectionThatLeavesOutTheSuiteIsRefused`). An allowed difference is judged both ways
  (`TestAnAllowedDifferenceIsJudgedBothWays`).
- **The reader fails what is wrong.** Each plant of the hub's own tool, of an answer, of a layout
  and of a write, fails it by the hold its note names (`TestEachPlantOfTheHubFailsByItsHold`), and
  so does each table of the README it reads, planted (`TestEachTableOfTheReadmeIsHeldBothWays`).
  Each entry point planted wrong, or left out, fails its case, and so does the library's refusal in
  place of the reader's caller refusal (`TestEachEntryPlantedWrongFails`,
  `TestEachEntryLeftOutFails`, `TestALibraryRefusalInPlaceOfACallersFails`). The reader's own tests
  ask a made-up library of `hubsuite/madeup_test.go` through a made-up hub, and plant a fault of
  each hold in it: an answer, a refusal held whole, nothing of the input in a refusal of a read or a
  write, a caller's refusal handed what the shape names, a spelling out of bounds and its read back,
  ranges and octets as Go has them, checks that agree, and a difference
  (`TestTheMadeUpSuitePasses`, `TestEachFaultOfTheLibraryFailsByItsHold`,
  `TestEveryPlantIsOfTheLibrary`, `TestAWritersReasonGivenAsALimitIsHeldByName`,
  `TestTheEntriesOfTheMadeUpLibraryAreHeld`, `TestTheMadeUpFiguresAreCountedFromTheCases`,
  `TestEachTableOfTheMadeUpReadmeIsHeldBothWays`, `TestTheListingIsHeldToTheReadmeBothWays`,
  `TestAMadeUpCheckoutAtAnotherCommitIsAFault`, `TestAMadeUpDifferenceIsHeldBothWays`,
  `TestEachExportIsAskedOrSetAside`, `TestWhatIsNotHeldIsListed`,
  `TestARefusalOfAnotherPackageIsAFault`, `TestTheSurroundingsOfARangeAreHeld`,
  `TestAQuestionTheShapeDoesNotAskIsAFault`, `TestEachArgumentTheShapeNamesIsHanded`,
  `TestAWriteThatIsAFunctionIsNamedForIt`, `TestARefusalThatWrapsIsHeldToWhatTheAdapterStates`,
  `TestACaseSkippedByTwoDeclarationsIsCountedOnce`,
  `TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain`, `TestTheFormsOfAReadAreHeld`,
  `TestABoundHandedIsHeldThoughTheAdapterReadsItNot`, `TestTheFigureOfAnOptionIsHeld`,
  `TestContinuesAreHeldToCharactersTheFormatReads`, `TestAWriteWithNoSpellingIsListed`,
  `TestAFigureOfNoNameAskedIsAFault`, `TestOctetsAreCountedByMaximalSubparts`,
  `TestThePartsHiddenAreHeldOfAReadThatIsAFunction`, `TestAStringOfBase16IsReadAsOctets`,
  `TestAWriteThatIsAFunctionAnswersAText`, `TestTheProseOfTheLengthsIsHeldOfMaxLengthAlone`,
  `TestTheCountedFiguresHoldEachName`, `TestEachPartOfARefusalAndAValueIsHeld`,
  `TestALengthRowWithAnOptionHoldsTheCasesThatSetIt`,
  `TestALimitOfTwoEndsHoldsATextToTheEndItBreaks`, `TestTwoMapsOfJSONAreTheSameOnlyByEveryKey`,
  `TestALengthOfNeitherEndIsBrokenByAnyOtherCount`,
  `TestThePartnerOfACaseIsOfItsFormatOptionsAndBound`, `TestTheRefusalACaseAsksIsOfItsKind`,
  `TestTheSmallRulesOfAPortsRefusal`, `TestTheWordsOfARefusalAreHeldInEachForm`,
  `TestATextIsAlteredOnlyPastTheIndex`, `TestACapabilityIsKnownByEachThatNamesIt`,
  `TestTheFigureOfABoundIsOfItsOptionAndItsRow`,
  `TestARefusalInsideAnotherIsOfTheLibraryToADepth`, `TestTheToolsNoteOfNoPlantIsNoPlant`,
  `TestAWriteDeclinesOnlyForTheCauseStated`,
  `TestAWriteThatIsAFunctionTakesTheFormatOnlyWhereItsFirstParameterDoes`,
  `TestTheNotesAreOneLineOfEachKind`, `TestAConstraintInForceByARuleIsStated`,
  `TestAMemberOfATypeOfSeveralFormatsIsStatedOnce`, `TestACaseAskedInNoRangeIsListed`,
  `TestAnAnswerIsComparedByItsType`, `TestOneTypeMayBeTheRefusalOfSeveralKinds`,
  `TestAFigureOfSeveralValuesIsHeldByEach`, `TestAFigureOfTheReadmeIsReadWithItsUnit`,
  `TestTheDigitBoundOfAWriteIsHeld`, `TestARunIsJudgedByMovingItAndByTheWordsOfOtherCases`,
  `TestARunOfTheTextAWriteWouldWriteIsListed`, `TestARunOfAnOctetsCaseIsMovedInTheOctets`,
  `TestAFormatOfNoHiddenPartsIsListed`, `TestAReadWhoseReceiverTakesNoCallerIsStated`,
  `TestAFormIsNamedByItsFunction`, `TestAVariadicFunctionIsCalled`,
  `TestARefusalOfOptionsAtAStepIsStated`, `TestAWritersReasonGivenAsASyntaxRefusalIsStated`,
  `TestTheCaseOfAPlantThatNamesAFaultMayFail`, `TestACopyKeepsTheModeOfEachFile`,
  `TestEachWritePlantOfTheHubFailsTheMadeUpReaderByItsHold`, `TestARowOfNoIndexIsNoPlantOfAnIndex`,
  `TestAnEntryUnderNoOptionIsHeldToTheStandardFormat`,
  `TestAnAccessorOfFieldsIsCountedAndASetAsideNamesATest`). Each check of the suite's files and of
  its README, and each statement of the adapter, planted wrong in the made-up hub, is found
  (`TestEachFaultOfTheMadeUpSuiteIsFound`, `TestEachStatementOfTheMadeUpAdapterIsHeld`).
- **Each export no case asks is held by a test of the port**, which the adapter names:
  `ScriptNamed` (`TestAScriptIsFoundByItsLongName`) and `ErrText`
  (`TestATextThatNamesNoValueIsErrText`) among them.
- **Each property is the file's, over every code point**, read a second time in the tests' own
  words from the hub's `ucd/`: `ID_Start`, `ID_Continue`, `XID_Start`, `XID_Continue` and
  `Default_Ignorable_Code_Point` (`TestCorePropertiesAgainstTheFile`), `White_Space` and
  `Pattern_White_Space` (`TestWhiteSpaceAgainstTheFile`), `Script` (`TestScriptAgainstTheFile`),
  `Joining_Type` (`TestJoiningTypeAgainstTheFile`), `Bidi_Class` with its nine older answers
  (`TestBidiClassAgainstTheFile`), `Canonical_Combining_Class=Virama`
  (`TestViramaAgainstTheFile`), `Identifier_Status` of every version
  (`TestIdentifierStatusAgainstTheFiles`), `Script_Extensions` of every version
  (`TestScriptExtensionsAgainstTheFiles`), the skeleton of every code point of every version
  (`TestSkeletonAgainstTheFiles`) and `NFKC_CF` (`TestNFKCCasefoldAgainstTheFile`). Each is run
  on a Go of 15.0 and one of 17.0, from the data of the version that each has
  (`TestVersionDirectoriesExist` holds that the hub has a directory for every version carried).
- **A code point the Go does not assign has none of the Go's properties**: it is no identifier
  character, has no joining type, is no virama, is of the script Unknown, is not allowed by the
  Unicode of the host, is folded to itself, and is no dependent vowel for the joiner context B, over
  every code point that 18.0 assigns and the Go does not
  (`TestACodePointTheHostDoesNotAssignHasNoProperty`).
- **The tables are what the generator writes**, from the data and from nothing else, in the same
  bytes each time, and a change to one line of a data file changes a table
  (`TestTheTablesAreWhatTheGeneratorWrites`, `TestAChangeToTheDataFailsTheCheck`).
- **The forms are UAX #15's for a run of marks of any length.** `norm` cuts a run after 30 with
  U+034F, so the library asks it first and answers with its own algorithm where the answer holds
  more of U+034F than the text did. The four forms are held to Unicode's `NormalizationTest.txt` of
  the Go's version (`TestTheFormsAgainstNormalizationTest`), the own algorithm to the same file and
  to `norm` on random short texts (`TestOwnFormAgainstNormalizationTest`,
  `TestOwnFormAgainstNormOnRandomTexts`), a run of 1 to 1,000 marks is put in order and composed as
  the standard says (`TestALongRunOfMarksIsUAX15`), and a U+034F that the text has is kept
  (`TestACombiningGraphemeJoinerIsKept`). A run of marks is not the only one that `norm` cuts: a run
  of characters of class 0 that compose backward (U+16127, a Hangul vowel or U+0B3E) is cut at 30
  too, and so the own algorithm is the answer for those as well. It takes the pairs that compose
  from a table read from `norm` once, which is held to `norm` for every pair that can compose
  (`TestTheCompositionsAreWhatNormMakes`), and no byte of no UTF-8 is composed across
  (`TestOwnFormComposesNothingAcrossABadByte`), nor is any form read past one that begins no
  character, whatever lead octet it is (`TestAnOctetOfNoCharacterIsACharacterOfItsOwn`).
  `NFKC_CASEFOLD` is made from a generated table, not from `golang.org/x/text/cases`, whose fold of
  the Cherokee is the lower case where Unicode's is the upper (`TestCherokeeIsFoldedToUpperCase`).
- **The levels and scripts of UTS #39 are held on a text of each**: the covering scripts of Han,
  Latin and Armenian included (`TestRestrictionLevelsAndScriptsOfKnownTexts`).
- **The zero values answer as the host does**: a scope that was never made is of the host's Unicode,
  and a format of the default length answers as `Standard` (`TestTheZeroValuesAnswerAsTheHostDoes`).
  A refusal for its length names the bound it broke and the value's length in code points, of every
  read and the write, of characters beyond U+FFFF and of a value the form shortened
  (`TestAConstraintNamesItsBound`, `TestALengthRefusalCountsCodePoints`), and `IdentifierEnd` takes
  a medial character only before a Continue one
  (`TestIdentifierEndStopsBeforeAMedialThatNothingFollows`).
- **ASCII_CASEFOLD folds A to Z and nothing else**, and says so of each letter
  (`TestAsciiCasefoldIsAskedOfEveryLetter`).
- **A format refuses by rule and byte index, and the rules are the hub's**: the text's length is
  judged first against the input ceiling of 8,192 code points, as given; then a byte that is no
  UTF-8, at the first of them; then more than 30 marks in a row, as given; then the form, once; then
  the value's length, in code points, min then max; then each character. `MaxLength` is 256 where it
  is nil, and 1 to 2,048 where it is set. The lengths, the options that make no format, each message
  compared whole, and the index into the text are held by the suite and by `TestParse`,
  `TestFormatOptions` and `TestAnIncoherentProfileIsRefused`. The `*Format` beside an error is nil,
  and the zero `Format` panics in every method, naming `NewFormat`
  (`TestTheZeroValuesAnswerAsTheHostDoes`). A format keeps none of the caller's pointers, and one
  made again from its accessors reads and writes as it does (`TestFormatOptions`,
  `TestTheAccessorsMakeTheFormatAgain`); any number of goroutines share one
  (`TestAFormatIsSharedByGoroutines`, run with `-race`). A `Format` is no comparable type, and two
  of the same options are two pointers (`TestTwoFormatsOfTheSameOptionsAreTwo`).
- **Every read has three forms, which agree**: a whole `string`, a range of one, and a range of a
  `[]byte`, each with its quiet form and its check, and the value function's three; an index is into
  the text given, and a range is read where it stands (`TestARangeIsReadWhereItStands`,
  `TestAValueFunctionIsHandedTheTextAndTheRange`, `FuzzRead`). A range out of the text panics with
  the library's message before any octet is read, and the length of a `[]byte` bounds it and not its
  capacity, which a slice expression alone would read to (`TestARangeOutOfTheTextPanics`). A read of
  octets judges the limits where the octets are, and copies a range that passes them once
  (`TestAReadOfOctetsCopiesTheRangeOnce`); one past the ceiling reads no more of the array than a
  read of a string does (`TestNoTextThatTheInputCeilingRefusesBySizeIsRead`). What a caller hands a
  write is not trusted, a string that is no UTF-8 among it, and a read keeps nothing of the array
  it was given (`TestWhatACallerHandsIsNeitherTrustedNorKept`).
- **A caller's refusal is handed what the README says, and its error is returned unwrapped**: a
  read's the very string it was given, the same memory, and of octets the array to the range's end
  as a string, the range, an index from the text's start, the value the form made where it changed
  the text and the index in it, a length's count and bound, and a limit's figure and place; a
  write's the caller's own string, and no text for a length
  (`TestACallersRefusalIsHandedWhatItSays`, `TestARefusalIsHandedTheVeryText`). No quiet read, check
  or successful call calls one (`TestTheQuietReadsCallNoRefusal`), and one that answers nil panics,
  as a nil value function does (`TestARefusalThatAnswersNilPanics`). A nil pointer of the caller's
  type in the options is the caller's and is called, a panic in it Go's own
  (`TestARefusalOfANilPointerIsTheCallersAndIsCalled`).
- **The write rule**: `Append` writes a text where `ParseString` reads it, which reads back as
  the same text and the same identifier, and refuses it alike, the destination left as it was to its
  capacity (`TestTheWriteRule`). The one exception is an identifier whose form lengthened a run of
  marks past 30, which a read and a write both refuse (`TestTheWriteRulesOneException`).
- **A field binds by its type**: a string has two reads of each shape, the identifier's and the
  text's, and one write, and a caller's own type binds through the value function
  (`TestAFieldBindsByShape`, `TestACallersTypeBindsThroughTheValueFunction`, in `tie/`).
- **The ceiling is a limit, and no length option moves it.** A text over 8,192 code points is a
  `*LimitError`: `Limit` `INPUT_LENGTH`, `Bound` 8192 and the byte `Index` of the 8,193rd code
  point, and nothing of the text. It is neither a `*SyntaxError` nor a `*ConstraintError`
  (`TestTheInputCeilingIsOfTheTextAsItIsGiven`, `TestALimitErrorHoldsNothingOfTheText`). The hub's
  README must list exactly that limit and the next, with their figures (`TestTheSuitePasses`).
- **More than 30 marks in a row is the second limit, and no form or option moves it.** It is a
  `*LimitError`: `Limit` `MARKS_IN_A_ROW`, `Bound` 30 and the byte `Index` of the run's first mark,
  and nothing of the text. A mark is a code point of `Mn`, `Mc` or `Me` by the Go's Unicode, and
  U+FF9E and U+FF9F; a default ignorable that is no mark neither counts nor ends a run; anything
  else ends it. The text is counted as given, so it holds under `NONE` and `ASCII_CASEFOLD` as
  under the rest, after the ceiling and a byte that is no UTF-8 and before the form. One scan of
  the text, which only a text of more than 62 bytes needs, and no allocation
  (`TestMarksInARowAreALimit`, `TestMarksInARowAreJudgedInTheirPlaceInTheOrder`,
  `TestAMarksInARowErrorHoldsNothingOfTheText`, `TestARunIsEndedByAsciiOfEveryLength`,
  `TestARunIsJudgedBeforeEveryForm`; `FuzzRead` holds it to another count). It is why the
  form's reordering is linear: no sort is over more than 63 non-starters. The port's own form code
  (`normalize.go`) is unchanged by it.
- **A length is in code points, and counts only where it must.** `MinLength` and `MaxLength` count
  the value, which the form makes, and never the text (`TestALengthIsOfTheValue`). A character is
  one however many bytes it has, and each maximal subpart of bytes that are no UTF-8 is one, which
  only the ceiling counts, since bytes that are no UTF-8 have no value. A text of no more bytes than
  the ceiling is not counted, one of more than four times it is refused unread, and one between is
  counted no further than the ceiling needs. The memory behind a text faults, so a text refused by
  its size and a count that runs on both fail where they read
  (`TestNoTextThatTheInputCeilingRefusesBySizeIsRead`,
  `TestTheInputCeilingIsCountedNoFurtherThanItNeeds`), and a read of a text refused at its place
  reads no further than the place (`TestAQuestionReadsOnlyWhatItNeeds`). The limits are held at, one
  under and one over with characters of one to four bytes (`TestALengthIsInCodePoints`). The
  ceiling's worst case is timed under every form by `BenchmarkParseAtTheCeiling`: U+1F82 and 30
  of U+0344 again and again, which is the longest run of non-starters that a format puts in order,
  U+FDFA, and "a" and U+1FAF. A letter and 8,191 marks in descending runs is refused for its run,
  at the first mark, and `BenchmarkParseOfARunOfMarksRefused` times that. A text that the form
  changed and that is refused for a character is the dearest refusal, whose index is found by
  O(log n) prefixes in the form:
  `BenchmarkParseOfALongTextRefusedAtItsLastCharacter`. The count that a refusal for a length
  holds is timed against `Valid`, which does not count, by `BenchmarkTheCountOfARefusedText`. The
  figures are the README's.
- **A value need not read again where its form lengthened a run of marks past 30.** The count is of
  the text as written (the hub's `docs/answers.md`, Marks in a row), so U+FF9E, U+FF9F, U+034E and
  27 of U+0344 are read under NFKC, whose value holds 57 marks in a row and is refused as a text
  (`TestAValueWhoseFormLengthenedARunIsRefusedWhenReadAgain`; `FuzzRead` holds any other value to
  reading again as itself). A form lengthens a run from one mark it makes three of, and from a
  letter after the run whose form begins with a mark: the text is read, and its identifier is
  written as itself at 30 in a row and refused by the read and the write past it
  (`TestARunThatAFormLengthensIsReadAndItsIdentifierJudgedAsWritten`).
- **A refusal holds no character of the text.** A `SyntaxError` is a rule and an index, and no text
  and no value: its message is compared whole, and neither `%v`, `%+v`, `%#v` nor `json.Marshal` of
  an error prints a character of the text (`TestARefusalHoldsNoCharacterOfTheText`), and a refusal
  at a character beyond ASCII, at bytes that are no UTF-8, for a length and for a limit holds none
  written or escaped (`TestNoRefusalHoldsACharacterOfTheTextWrittenOrEscaped`). A `Violation`, which
  a question answers, holds the code point it found and prints none. A refusal of the library's
  holds the value in no field (the owner, 2026-12-17, ltr8-io/ltr8-unicode-identifier#58); a
  caller's own is handed it, beside the text.
- **A refusal's index is into the text the caller passed**, in bytes, and where the form changed the
  text it is the start of the character written whose form holds the one refused: `writtenIndex` of
  `written.go`, the bisection that the hub's `docs/parser.md`, The index, "How a port finds it",
  states. It bisects the code point boundaries by the length of each prefix's form, on two
  properties of the forms that `TestTheFormsOfPrefixesAreWhatTheBisectionAssumes` holds over every
  form: a prefix whose form is the value's ends a segment, and a prefix's form is at most `shrink`
  (4) bytes longer than a later one that is the value's. `TestTheFormOfALongerPrefixCanBeShorter`
  holds why the length is no key alone. The index is held to the cases of the hub and to the rows of
  `refusedTexts`, among them the examples of the hub's `docs/parser.md`, The index
  (`TestARefusalInTheFormIsAtTheCharacterWrittenThatItCameFrom`), to the longest value under each
  form (`TestTheLongestValueIsRefusedAtItsLastCharacter`), to a run the form makes as one
  (`TestALongRunTheFormMakesAsOneIsAnsweredByItsStart`), to the scan of every prefix over random
  texts (`TestARandomTextIsRefusedWhereTheScanOfEveryPrefixRefusesIt`), to O(log n) prefixes in the
  form (`TestALongTextIsRefusedWithLogarithmicallyManyPrefixesInTheForm`), and to holding nothing of
  the text (`TestARefusalOfAChangedTextHoldsNothingOfIt`). It is exact in bytes past a character
  beyond U+FFFF, by every read, the write and a caller's refusal
  (`TestAnIndexCountsBytesPastACharacterBeyondTheBasicPlane`). A caller that wants the value gives
  the format a `ReadRefusal`, whose `Syntax` is handed it, or makes it with `Normalization().Apply`
  and `Profile.Violation`.
- **`Adds` answers the medial characters too**, and a profile's sets are canonical: two profiles of
  the same sets are `==` whatever order and repeats they were declared with, and the zero profile
  is the plain one (`TestAddsHoldsTheMedialCharacters`, `TestProfilesOfTheSameSetsAreEqual`).
- **A profile answers for each set it holds**: a Start, a Continue, a medial and an added character
  are each what only its set says, and an excluded one is none
  (`TestAProfileAnswersForEachSetItHolds`).
  A character that the profile adds is no restricted character
  (`TestARestrictedCharacterIsOneNeitherTheFileNorTheProfileAdmits`).
- **A joiner has its contexts exactly**: A1 takes Transparent marks on both sides of the joiner
  (`TestAJoinerStandsBetweenTransparentMarksOfBothSides`).
- **The levels and combinations are held at their edges**: U+0080 is no ASCII, an empty combination
  covers no text, ASCII_ONLY admits no combination, UNRESTRICTED admits a restricted character, a
  joiner is no restricted character (`TestAdmissionByLevelAndCombination`), and Han and Latin are
  one script from 18.0 alone (`TestHanAndLatinAreOneScriptFrom18`).
- **A scope's collision holds no more than its names**
  (`TestACollisionHoldsNoMoreThanItsNames`). A violation of a medial character at the end names it
  (`TestAMedialAtTheEndIsNamed`). A byte that is no UTF-8 is no character of a profile that adds
  U+FFFD (`TestAByteOfNoUTF8IsNoCharacterOfAProfileThatAddsU_FFFD`). The message of a length says
  what it counts (`TestTheMessageOfALengthSaysWhatItCounts`).
- **The halves of a pair that a form or a skeleton brings together stay two**, six bytes, as the
  hub's `docs/differences.md` says (`TestHalvesOfAPairThatComeTogetherStayApart`).
- **U+11A7 is no trailing consonant**: a syllable keeps it after it, in a run that `norm` cuts and
  in one it does not (`TestAHangulSyllableKeepsU11A7AfterItInARunNormCuts`).
- **A scope never reports a name as a look-alike of itself**, keeps the first name of a skeleton
  and as many names as there are skeletons (`TestALookAlikeIsAnotherName`). A version is read from
  its whole text: `"16"` is no version (`TestAVersionIsReadFromItsWholeText`).
- **Every named value has a text form**, written and read back as itself for each of its values and
  for none past the last (`TestTextForms`, `TestEveryNamedValueIsReadBackAsItself`). A struct with
  no exported field has one that is an error, so that `encoding/json` never writes `{}`
  (`TestTextForms`), and a `Unicode`, held by value or by pointer, is written as its version.
  `UnmarshalText` refuses a text over the default length; for the named values that changes no
  answer, since no name is as long, and it is held by `TestJSONV2` on Go 1.27 and later for a text
  of 300 bytes. `encoding/json/v2` is held on Go 1.27 and later: null, text that is no UTF-8 and
  the error inside a `*json.SemanticError` (`TestJSONV2`).
- **A Unicode is its caller's own.** `Of`, `Latest` and `Runtime` give a pointer to a new copy, so
  that decoding into a field that holds one changes no other, and a scope keeps the version it was
  made of. The zero `Unicode` is the Unicode of 15.0, and the zero `ConfusableScope` is of the
  host's (`TestDecodingIntoAUnicodeChangesNoOther`, run with `-race`).
- **A question allocates nothing where it can**: a read of every form but octets, a quiet read, a
  check, a write into a buffer that holds it, a refusal through a caller's refusal that answers a
  held error, and a judgement of a text in its form allocate none, a refusal of a text in its form
  is one allocation, one of a text that the form changed puts O(log n) prefixes in the form to find
  its index (and `Valid`, and a refusal for a length or an empty value, put none), and a text that
  is kept holds no more than its size (`TestAReadOfATextInItsFormAllocatesNothing`,
  `TestARefusalOfATextInItsFormIsOneAllocation`, `TestATextThatIsKeptHoldsNoMoreThanItsSize`).
- **No question costs more than its text**: each is asked of the text that should cost it the most,
  at two sizes, and allocates bytes that are a multiple of the text's, and a number of allocations
  that is in line with its length (`TestNoQuestionCostsMoreThanItsText`). The texts include the runs
  that `norm` cuts: marks, U+0F81, U+16127, Hangul vowels and U+0B3E, under each form. No test reads
  a clock: `BenchmarkDearest`, `BenchmarkParse` and `BenchmarkProperties` time them for the README.
  The run that `norm` cuts is searched for: every character of class 0 that composes backward and
  U+0F81, after four kinds of starter, under each form
  (`TestNoRunThatNormCutsCostsMoreThanItsText`).
  `TestSearchTheDearestText` is the search for the README's table of the dearest text of each
  question: a person runs it with `LTR8_SEARCH=1`, since it reads a clock, and it fails where a text
  is dearer than the README says. `LTR8_SEARCH=memory` runs the search for bytes alone, which is
  quick; `LTR8_QUESTION=` names the questions.
- **A code point that is out of range answers false or Unknown and never panics**, and an index that
  is outside a text panics (`TestOutOfRange`).
- **Every read agrees with the others for any bytes and any options**: a parse and a `Valid`, a
  value that is in the form and is read again as itself, an index before a character, a form that
  is stable and a skeleton that is in NFD (`FuzzRead`), and a length against a count of code points
  that is Table 3-7 written out in the test (`TestCodePointsOfTheFuzzOracle`).
- **The surface is what the hub lists** (`TestThePublicSurface`), the examples are run
  (`ExampleFormat_Parse` and the others), and the dependencies are the family's units library and
  the normalization (`TestTheDependenciesAreTheFamilyAndNormalization`).
- **The repository is tidy**: no control character, lines within 100 columns, and every test named
  here exists (`TestNoLiteralControlCharacters`, `TestLinesAreWithin100Columns`,
  `TestEveryTestThatClaudeMdNamesExists`).
