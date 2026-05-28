package heaps

type Tweet struct {
	TweetId int
	TimeStamp int
}

type Twitter struct {
	TimeStamp int
	Tweets map[int][]Tweet
	Following map[int]map[int]struct{}
}

func Constructor() Twitter {
   return Twitter{
		TimeStamp: 0,
		Tweets: make(map[int][]Tweet),
		Following: make(map[int]map[int]struct{}),
   }
}

func (this *Twitter) PostTweet(userId int, tweetId int)  {
    if _, ok := this.Tweets[userId]; !ok {
    	this.Tweets[userId] = []Tweet{}
    }

    this.TimeStamp++
    this.Tweets[userId] = append(this.Tweets[userId], Tweet{TimeStamp: this.TimeStamp, TweetId: tweetId})
}

func (this *Twitter) GetNewsFeed(userId int) []int {
    var feed []int

    pq := NewPQ[[]int](func (a, b []int) bool { return a[0] > b[0]})

    var feedUsers []int
    followers := this.Following[userId]
    feedUsers = append(feedUsers, userId)
    for follow, _ := range followers {
   		feedUsers = append(feedUsers, follow)
    }

    for _, uid := range feedUsers {
    	userTweets := this.Tweets[uid]

     	if len(userTweets) > 0 {
      		idx := len(userTweets) - 1
        	t := userTweets[idx]

         	pq.HPush([]int{t.TimeStamp, t.TweetId, uid, idx})
      	}
    }

    for pq.Len() != 0 && len(feed) < 10 {
    	curr := pq.HPoll()
    	feed = append(feed, curr[1])

     	nextIdx := curr[3] - 1
      	if nextIdx >= 0 {
       		uid := curr[2]
         	tweet := this.Tweets[uid][nextIdx]
          	pq.HPush([]int{tweet.TimeStamp, tweet.TweetId, uid, nextIdx})
       }
    }
    
    return feed
}


func (this *Twitter) Follow(followerId int, followeeId int)  {
	if _, ok := this.Following[followerId]; !ok {
		this.Following[followeeId] = make(map[int]struct{})
	}

	this.Following[followerId][followeeId] = struct{}{}
}


func (this *Twitter) Unfollow(followerId int, followeeId int)  {
	if _, ok := this.Following[followerId]; !ok {
		return
	}
	
    delete(this.Following[followerId], followeeId)
}