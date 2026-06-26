package main

type Counter struct {
	Count int
}

func (c *Counter) increment() {
	c.Count += 1
}

func main() {

	counter := Counter{Count: 1}

	go counter.increment()
	go counter.increment()
	go counter.increment()
}
