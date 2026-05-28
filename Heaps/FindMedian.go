package heaps

type MedianFinder struct {
    MaxHeap *PQ[int]
    MinHeap *PQ[int]
}


func ConstructorMedian() MedianFinder {
	maxHeap := NewPQ[int](func(a,b int) bool{ return a > b})
	minHeap := NewPQ[int](func(a,b int) bool{ return a < b})
	
    return MedianFinder{
   		MaxHeap: maxHeap,
    	MinHeap: minHeap,
    }
}


func (this *MedianFinder) AddNum(num int)  {
    this.MaxHeap.HPush(num)

    if this.MinHeap.Len() > 0 && this.MaxHeap.Peek() > this.MinHeap.Peek() {
    	this.MinHeap.HPush(this.MaxHeap.HPoll())
    }

    if this.MaxHeap.Len() > this.MinHeap.Len() + 1 {
    	this.MinHeap.HPush(this.MaxHeap.HPoll())
    }else if this.MinHeap.Len() > this.MaxHeap.Len(){
    	this.MaxHeap.HPush(this.MinHeap.HPoll())
    }
}


func (this *MedianFinder) FindMedian() float64 {
    if this.MaxHeap.Len() == this.MinHeap.Len() {
    	return (float64(this.MaxHeap.Peek()) + float64(this.MinHeap.Peek()))/ 2.0
    }

    return float64(this.MaxHeap.Peek())
}
