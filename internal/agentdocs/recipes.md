# The recipes

The usual tasks of a model, each with the construct that does it, the smallest model that builds, and its limits. Every sample here is checked by the compiler's tests. The guide's appendix A has the same tasks for people (https://github.com/tycheg/reasonr-docs/blob/main/08-guide/appendix/a-i-want-to.md).

## Change a field

A command decides, an event assigns.

```rr
role receptionist

aggregate Patient
  id uuid
  phone string

  command(receptionist) ChangePhone(newPhone string)
    phoneChanged(number: newPhone)

  event phoneChanged(number string)
    phone = number
```

Limits: no assignment in a command (E0301), no decision in an event (E0302); parameter names differ from field names (E0103).

## Refuse a request, with every problem at once

```rr
role receptionist

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    if [id]
      alreadyRegistered()
    if fullName.trim() == ""
      nameRequired()
    if hasErrors
      return
    registered(fullName: fullName.trim())

  event registered(fullName string)
    name = fullName

  error alreadyRegistered
  @title("Enter the patient's name")
  error nameRequired
```

Limits: any error cancels the whole unit of work; errors are not caught.

## Check the outcome of a command

```rr
role receptionist

aggregate Appointment
  id uuid
  moves int

  command(receptionist) Move()
    moved()
    if after.moves > 3
      tooManyMoves()

  event moved()
    moves = moves + 1

  error tooManyMoves
```

Limits: fields are the snapshot at the command's start; `after` has the command's events applied.

## Let the engine number records

```rr
role receptionist

aggregate Invoice
  id sequence
  amount decimal

  @create
  command(receptionist) Issue(sum decimal)
    issued(sum: sum)

  event issued(sum decimal)
    amount = sum
```

Limits: `@create` only with `id uuid` or `id sequence` (E1424); tests still choose the id: `[i1].Issue(sum: 5)`.

## Show a record

```rr
role receptionist

value PatientCard
  name string

aggregate Patient
  id uuid
  name string

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    if p == none
      notFound()
      return
    return PatientCard(name: p.name)

  error notFound
```

Limits: a query returns values, has no effects, reads only its own type.

## List and search

```rr
role receptionist

value PatientRow
  patientId Patient.Id
  name string

aggregate Patient
  id uuid
  name string
  city string

  @text
  index byName(name)
  index byCity(city, name)

  query(receptionist) Find(text string?, inCity string?, pageReq PageRequest) page<PatientRow>
    return [Patient]
      .where(byName.matches(text))
      .where(city == inCity?)
      .sort(name)
      .page(pageReq)
      .select(PatientRow(patientId: id, name: name))
```

Limits: `.page` or `.limit(≤ 100)`; `.where` is `&&` of field-against-value; `value?` drops a condition whose value is `none` (an empty filter of the screen); W1240 without an index.

## Forbid duplicates

```rr
aggregate Patient
  id uuid
  phone string

  @unique(phoneTaken)
  index byPhone(phone)

  error phoneTaken
```

## Ask another record to agree

```rr
role receptionist

aggregate Doctor
  id uuid
  onLeave bool

  command acceptBooking()
    if onLeave
      doctorOnLeave()

  error doctorOnLeave

aggregate Appointment
  id uuid
  doctor Doctor.Id?

  command(receptionist) Book(withDoctor Doctor.Id)
    if ![withDoctor]
      unknownDoctor()
      return
    [withDoctor].acceptBooking()
    booked(doctorId: withDoctor)

  event booked(doctorId Doctor.Id)
    doctor = doctorId

  error unknownDoctor
```

Limits: never read `[withDoctor]`'s fields (E0217); its error cancels the booking.

## Keep a rule under concurrency

The record that owns the data refuses; the others call it.

```rr
role receptionist

value ScheduleKey
  doctor Doctor.Id
  day date

aggregate Doctor
  id uuid

aggregate Schedule
  id ScheduleKey
  taken set<time>

  command take(slot time)
    if taken.contains(slot)
      slotTaken()
      return
    took(slot: slot)

  event took(slot time)
    taken = taken.with(slot)

  error slotTaken

aggregate Appointment
  id uuid

  command(receptionist) Book(withDoctor Doctor.Id, onDay date, at time)
    [Schedule.Id(ScheduleKey(doctor: withDoctor, day: onDay))].take(slot: at)
    booked()

  event booked()
```

## Use another record's data

```rr
role receptionist

value DoctorInfo
  name string

aggregate Doctor
  id uuid
  name string

  query info(doctorId Doctor.Id) DoctorInfo
    return DoctorInfo(name: [doctorId]?.name ?? "")

aggregate Appointment
  id uuid
  doctorName string

  command(receptionist) Book(withDoctor Doctor.Id)
    prepare
      let d DoctorInfo = Doctor.info(doctorId: withDoctor)
    booked(nameOfDoctor: d.name)

  event booked(nameOfDoctor string)
    doctorName = nameOfDoctor
```

Limits: typed `let`s only (E1231); a snapshot, not a lock; a command with `prepare` is called from outside, not by another command.

## Name a computation others may replace

```rr
enum Specialty
  therapist
  surgeon

aggregate Appointment
  id uuid
  price decimal

  command book(field Specialty)
    booked(fee: price(of: field))

  event booked(fee decimal)
    price = fee

  rule price(of Specialty) decimal
    if of == surgeon
      return 120
    return 50
```

Limits: pure; not callable in an event; an extension may replace it.

## A value always valid, and a fixed list of choices

```rr
enum Specialty
  therapist
  dentist

value Period
  from date
  to date

  check(from <= to)
```

## Do something later

```rr
role receptionist

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  reminder Timer.Id?

  command(receptionist) Book(forPatient Patient.Id, visitAt timestamp)
    let t = schedule(at: visitAt - 1d, run: remind())
    booked(patientId: forPatient, timer: t)

  command(receptionist) Cancel()
    cancel(reminder)
    cancelled()

  command remind()
    remindPatient(appointmentId: id, to: patient)

  event booked(patientId Patient.Id, timer Timer.Id)
    patient = patientId
    reminder = timer

  event cancelled()
    reminder = none

  notification remindPatient(appointmentId Appointment.Id)
```

Limits: a timer runs a command of its own record (E0402); a notification from it names `to:`.

## A status with allowed moves and a timeout

```rr
role receptionist

enum VisitStatus
  booked
  visited
  noShow
  cancelled

aggregate Appointment
  id uuid
  status VisitStatus
  lateAt timestamp

  machine(status, [
    booked: [visited, noShow, cancelled],
  ])
  timeout(booked, at: lateAt, go: noShow)

  @when(booked)
  command(receptionist) Cancel()
    cancelled()

  event cancelled()
    status = cancelled
```

Limits: a move the map does not list is `wrongTransition`; a guarded command in another state is `wrongState`.

## Ask another system and wait for its answer

```rr
role receptionist
role payments

external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal, timeout Timer.Id)

aggregate Appointment
  id uuid
  paid bool
  charge Timer.Id?

  command(receptionist) TakeDeposit(amount decimal)
    let t = schedule(at: now + 15m, run: noAnswer())
    Payments.charge(appointmentId: id, amount: amount, timeout: t)
    charging(timer: t)

  command(payments) Paid()
    cancel(charge)
    paidSet()

  command noAnswer()
    gaveUp()

  event charging(timer Timer.Id)
    charge = timer

  event paidSet()
    paid = true

  event gaveUp()
```

Limits: a request returns nothing (E0214) and leaves after commit; tests use a `fake` in `*.fake.rr`.

## Ask another system before acting

```rr
role receptionist
role insurer

value Coverage
  covered bool

external(insurer) Insurer
  @cache(1h)
  query covers(policy string) Coverage

aggregate Appointment
  id uuid
  free bool

  command(receptionist) Book(policy string)
    prepare
      let c Coverage = Insurer.covers(policy: policy)
    booked(insured: c.covered)

  event booked(insured bool)
    free = insured
```

Limits: only in `prepare` and queries (E1230); no answer in 2 s is `unavailable`.

## Change many records

```rr
role admin

value VisitRef
  appointmentId Appointment.Id

aggregate Doctor
  id uuid

  command(admin) ReportSick(day date)
    fanout(over: Appointment.ofDoctorDay(doctorId: id, onDay: day), run: cancelForIllness())

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date

  index byDoctorDay(doctor, day)

  command cancelForIllness()
    cancelled()

  event cancelled()

  query ofDoctorDay(doctorId Doctor.Id, onDay date, pageReq PageRequest) page<VisitRef>
    return [Appointment]
      .where(doctor == doctorId && day == onDay)
      .page(pageReq)
      .select(VisitRef(appointmentId: id))
```

Limits: the query returns `page<Row>` and takes a `PageRequest` (E1280); tests run it on `clock(+1s)`.

## Count without conflicts

```rr
role doctor

aggregate ClinicDay
  id string
  visits int

  command(doctor) Count()
    counted()

  event counted()
    visits = visits + 1
```

Limits: stays conflict-free only while the command reads and checks nothing.

## Who may call

```rr
role receptionist

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(Patient) Book()
    booked(patientId: me)

  command(patient, receptionist) Cancel()
    cancelled()

  event booked(patientId Patient.Id)
    patient = patientId

  event cancelled()
```

`Patient` is any patient (`me` inside), `patient` the one in the field, `receptionist` a role.

## Only their own

```rr
actor Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?

@default
scope OwnVisits(me Doctor) Appointment
  return doctor == me
```

## Personal data

```rr
role receptionist

actor Patient
  id uuid
  @sensitive phone string?

  command(receptionist) Register(@sensitive phoneNumber string)
    registered(phoneNumber: phoneNumber)

  command(self, receptionist) Forget()
    forget(id)

  event registered(@sensitive phoneNumber string?)
    phone = phoneNumber
```

Limits: sensitive values go only to sensitive places (E0901).

## A report across records

```rr
role doctor

projection VisitLog
  id Appointment.Id
  doctorName string
  price decimal

aggregate Appointment
  id uuid
  doctorName string
  price decimal

  command(doctor) Visit()
    VisitLog(id: VisitLog.Id(id), doctorName: doctorName, price: price)
```

Limits: a row is written whole by one record (E0305); no bulk updates; `delete(rowId)`.

## A customer's difference

```rr
aggregate Appointment
  id uuid
  price decimal

  command book(fee decimal)
    booked(deposit: prepayment(fee: fee))

  event booked(deposit decimal)
    price = deposit

  rule prepayment(fee decimal) decimal
    return 0

# file: extensions/northside/appointment.rr
extend Appointment
  rule prepayment(fee decimal) decimal
    return round(fee * 0.3, 2)
```

Limits: an extension adds members and replaces rules only (E1003); a base test it breaks is `exclude(test:, reason:)`.

## Unfinished work

```rr
role receptionist

## Booking by card, tried in one clinic first
feature cards(since: date"2027-01-10")

aggregate Appointment
  id uuid

  command(receptionist) BookByCard()
    if !cards
      cardsNotYet()
      return
    booked()

  event booked()

  error cardsNotYet
```

Limits: one flag per condition, none in events; tests with `@feature(cards)`.

## A screen

```rr
role receptionist

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp

value VisitCard
  startsAt timestamp

aggregate Appointment
  id uuid
  startsAt timestamp

  index byTime(startsAt)

  command(receptionist) Cancel(reason string)
    cancelled(reason: reason)

  event cancelled(reason string)

  query(receptionist) All(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt))

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(startsAt: [appointmentId]?.startsAt ?? now)

@title("Visits")
screen Visits
  Table(Appointment.All, onOpen: Visit)

@title("Visit")
screen Visit(appointmentId Appointment.Id)
  Card(Appointment.Card)
    Actions
      Edit(Appointment.Cancel)

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Visits
```

Limits: arguments bind by name and type; a screen needing a parameter is opened, not put in the menu (E0710).

## A test

```rr
role receptionist

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    if [id]
      alreadyRegistered()
      return
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  error alreadyRegistered

# file: patient.test.rr
test "A patient is registered once"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  when
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  then
    error(alreadyRegistered())
```

`then` also takes `Query(…).as(who).matches(…)`, `.contains(…)`, `notification(n(…), to: x)`, `request(System.req(…))`; `when` may be `clock(+1h)`; `meanwhile` after a command with `prepare` tests a race.
